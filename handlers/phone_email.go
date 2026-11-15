package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"strings"

	"Order-site/brand"
	emailer "Order-site/email"
	"Order-site/errors"
	"Order-site/middleware"
	"Order-site/render"
)

// How a new phone number gets confirmed. Set PHONE_OTP_PROVIDER to "firebase" or "termii"
// to send a text message instead. Anything else (including nothing) uses an email link.
const (
	phoneByEmail    = "email"
	phoneByFirebase = "firebase"
	phoneByTermii   = "termii"
)

func phoneProvider() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PHONE_OTP_PROVIDER"))) {
	case "firebase":
		return phoneByFirebase
	case "termii", "sms":
		return phoneByTermii
	default:
		return phoneByEmail
	}
}

// emailPhonePrefix marks confirmation links in phone_verifications, apart from text-message ids.
const emailPhonePrefix = "em_"

// maskEmail shows enough of an address to recognise it without exposing it: j***@gmail.com
func maskEmail(addr string) string {
	at := strings.LastIndex(addr, "@")
	if at < 1 {
		return addr
	}
	return addr[:1] + "***" + addr[at:]
}

// openMailLink returns a button link that takes the person to their inbox.
func openMailLink(addr string) string {
	at := strings.LastIndex(addr, "@")
	if at < 0 {
		return ""
	}
	switch strings.ToLower(addr[at+1:]) {
	case "gmail.com", "googlemail.com":
		return "https://mail.google.com/mail/?authuser=" + url.QueryEscape(addr)
	case "outlook.com", "hotmail.com", "live.com", "msn.com":
		return "https://outlook.live.com/mail/"
	case "yahoo.com", "ymail.com", "yahoo.co.uk":
		return "https://mail.yahoo.com/"
	case "icloud.com", "me.com", "mac.com":
		return "https://www.icloud.com/mail"
	case "proton.me", "protonmail.com":
		return "https://mail.proton.me/"
	}
	return "mailto:"
}

// startEmailPhoneConfirm emails the account owner a link that confirms a new phone number,
// then shows the "check your email" page. The number is saved only after the link is opened.
func (h *Handlers) startEmailPhoneConfirm(w http.ResponseWriter, r *http.Request, userID int, phone string) {
	var addr string
	if err := h.DB.QueryRow("SELECT email FROM users WHERE id = $1", userID).Scan(&addr); err != nil || addr == "" {
		errors.Render(w, "Your account has no email address to send the link to.", http.StatusBadRequest)
		return
	}
	base := brand.SiteURL()
	if base == "" {
		fmt.Println("Phone confirmation email not sent: set APP_BASE_URL to the site's public address")
		errors.Render(w, "We could not send the email right now. Please try again later.", http.StatusInternalServerError)
		return
	}

	token, err := generateToken()
	if err != nil {
		errors.Render(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	// Only a fingerprint of the token is stored. Older unused links for this person stop working.
	h.DB.Exec("DELETE FROM phone_verifications WHERE user_id = $1 AND pin_id LIKE $2", userID, emailPhonePrefix+"%")
	if _, err := h.DB.Exec(`
		INSERT INTO phone_verifications (pin_id, user_id, phone) VALUES ($1, $2, $3)
	`, emailPhonePrefix+middleware.HashToken(token), userID, phone); err != nil {
		fmt.Println("Save phone confirmation error:", err)
		errors.Render(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	link := fmt.Sprintf("%s/account/phone/confirm?token=%s", base, token)
	body := fmt.Sprintf(`<h1>Confirm your phone number</h1>
<p>You asked to add the phone number <strong>0%s</strong> to your %s account.</p>
<p>Tap the button to confirm it is yours. The link works for 30 minutes.</p>
<p><a href="%s" style="display:inline-block;padding:12px 20px;background:#1a4d33;color:#fff;border-radius:10px;text-decoration:none;font-weight:bold">Confirm my number</a></p>
<p>If you did not ask for this, ignore this email and nothing will change.</p>`,
		template.HTMLEscapeString(strings.TrimPrefix(phone, "234")), template.HTMLEscapeString(brand.Name()), link)
	if err := emailer.Send(addr, "Confirm your phone number", body); err != nil {
		fmt.Println("Phone confirmation email error:", err)
		errors.Render(w, "We could not send the email. Please try again in a moment.", http.StatusInternalServerError)
		return
	}

	tmpl, err := render.Page("verify-phone.html")
	if err != nil {
		errors.Render(w, "Something went wrong", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, struct {
		Phone, PhoneE164, PinID string
		Firebase                bool
		Email                   bool
		MaskedEmail             string
		OpenMailURL             string
	}{
		Phone: phone, PhoneE164: "+" + phone, Email: true,
		MaskedEmail: maskEmail(addr), OpenMailURL: openMailLink(addr),
	})
}

// ConfirmPhoneEmail is the page the emailed link opens. Opening it proves the person can read
// the account's email, so it works on any device, even one that is not logged in.
func (h *Handlers) ConfirmPhoneEmail(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		errors.Render(w, "This confirmation link is not valid.", http.StatusBadRequest)
		return
	}
	pinID := emailPhonePrefix + middleware.HashToken(token)

	var userID int
	var phone string
	err := h.DB.QueryRow(`
		SELECT user_id, phone FROM phone_verifications
		WHERE pin_id = $1 AND created_at > NOW() - INTERVAL '30 minutes'
	`, pinID).Scan(&userID, &phone)
	if err != nil {
		errors.Render(w, "This link has expired or was already used. Please request a new one from your profile.", http.StatusBadRequest)
		return
	}

	if _, err := h.DB.Exec("UPDATE users SET phone = $1 WHERE id = $2", phone, userID); err != nil {
		errors.Render(w, "This phone number is already registered to another account.", http.StatusConflict)
		return
	}
	h.DB.Exec("DELETE FROM phone_verifications WHERE pin_id = $1", pinID)
	http.Redirect(w, r, "/account?updated=true", http.StatusSeeOther)
}

// PhoneConfirmStatus lets the "check your email" page notice, without a refresh, that the
// link was opened (possibly on another device).
func (h *Handlers) PhoneConfirmStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := requestUserID(h, r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]bool{"confirmed": false})
		return
	}
	phone := normalizePhone(r.URL.Query().Get("phone"))
	var confirmed bool
	h.DB.QueryRow("SELECT phone = $1 FROM users WHERE id = $2", phone, userID).Scan(&confirmed)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]bool{"confirmed": confirmed})
}
