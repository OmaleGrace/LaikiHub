package main

import (
	"fmt"
	"os"
	"strings"

	"Order-site/brand"
)

// startupWarnings lists configuration problems worth seeing in the logs at boot. Nothing here stops
// the site from starting: each feature degrades on its own when its settings are missing.
func startupWarnings() []string {
	var w []string
	set := func(k string) bool { return strings.TrimSpace(os.Getenv(k)) != "" }

	if brand.SiteURL() == "" {
		w = append(w, "APP_BASE_URL is not set: links in emails, SMS and the sitemap will be wrong")
	}
	switch key := strings.TrimSpace(os.Getenv("PAYSTACK_SECRET_KEY")); {
	case key == "":
		w = append(w, "PAYSTACK_SECRET_KEY is not set: online payment is unavailable")
	case strings.HasPrefix(key, "sk_test_"):
		w = append(w, "Paystack is in TEST mode (sk_test_ key): real payments are not taken")
	}
	if !set("MAIN_ADMIN_EMAIL") {
		w = append(w, "MAIN_ADMIN_EMAIL is not set: using the built-in default owner address")
	}
	if !set("BREVO_API_KEY") {
		w = append(w, "BREVO_API_KEY is not set: no emails (receipts, password resets, alerts) will be sent")
	}
	if !set("CLOUDINARY_CLOUD_NAME") || !set("CLOUDINARY_API_KEY") || !set("CLOUDINARY_API_SECRET") {
		w = append(w, "Cloudinary is not configured: uploaded pictures are stored in the database")
	}
	if !set("TRUSTED_PROXY_COUNT") {
		w = append(w, "TRUSTED_PROXY_COUNT is not set: rate limits use the direct connection address (set 1 behind Render)")
	}
	return w
}

func logStartupWarnings() {
	for _, msg := range startupWarnings() {
		fmt.Println("config:", msg)
	}
}
