package handlers

import "testing"

func TestPhoneProviderDefaultsToEmail(t *testing.T) {
	cases := map[string]string{"": phoneByEmail, "email": phoneByEmail, "nonsense": phoneByEmail,
		"firebase": phoneByFirebase, "Firebase": phoneByFirebase, "termii": phoneByTermii, "sms": phoneByTermii}
	for in, want := range cases {
		t.Setenv("PHONE_OTP_PROVIDER", in)
		if got := phoneProvider(); got != want {
			t.Errorf("PHONE_OTP_PROVIDER=%q: got %q, want %q", in, got, want)
		}
	}
}

func TestMaskEmail(t *testing.T) {
	if got := maskEmail("grace@gmail.com"); got != "g***@gmail.com" {
		t.Errorf("got %q", got)
	}
	if got := maskEmail("nonsense"); got != "nonsense" {
		t.Errorf("got %q", got)
	}
}

func TestOpenMailLink(t *testing.T) {
	if got := openMailLink("a@gmail.com"); got != "https://mail.google.com/mail/?authuser=a%40gmail.com" {
		t.Errorf("gmail: %q", got)
	}
	if got := openMailLink("a@HOTMAIL.com"); got != "https://outlook.live.com/mail/" {
		t.Errorf("outlook: %q", got)
	}
	if got := openMailLink("a@mycompany.ng"); got != "mailto:" {
		t.Errorf("unknown domain should open the mail app: %q", got)
	}
	if got := openMailLink("bad"); got != "" {
		t.Errorf("no @ should give no link: %q", got)
	}
}
