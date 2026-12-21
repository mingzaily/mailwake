package content

import (
	"strings"
	"testing"
)

func TestBuiltInKeywordsCoverSupportedLanguages(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"german", "Ihr Bestätigungscode lautet 482913.", "482913"},
		{"french", "Votre code de vérification est 482913.", "482913"},
		{"french typographic apostrophe", "Code d’accès : 482913", "482913"},
		{"spanish", "Tu CÓDIGO DE VERIFICACIÓN es 482913.", "482913"},
		{"portuguese", "Seu código de verificação é 482913.", "482913"},
		{"wrapped phrase", "Votre code de\nvérification est 482913.", "482913"},
		{"microsoft chinese", "安全代码: 482913", "482913"},
		{"traditional chinese", "您的登入碼是 482913", "482913"},
		{"korean without space", "인증코드 482913", "482913"},
		{"postal code", "Código postal 482913", ""},
		{"promo code", "Code promo 482913", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := builtin.Detect("", "", tc.text); got.Code != tc.want {
				t.Fatalf("got %+v, want %q", got, tc.want)
			}
		})
	}
}

func TestAddedKeywords(t *testing.T) {
	d := NewCodeDetector(CodeRules{Keywords: []string{"magic number", "口令", "C++ key"}})
	for _, tc := range []struct{ name, subject, text, want string }{
		{"any case", "", "Your MAGIC  Number is 482913.", "482913"},
		{"in subject", "口令", "482913", "482913"},
		{"literal punctuation", "", "c++ key 482913", "482913"},
		{"whole word", "", "Your magic numbers were 482913.", ""},
		{"built-in still applies", "", "Your verification code is 730215.", "730215"},
		{"exclusions still apply", "", "magic number order #482913", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := d.Detect("", tc.subject, tc.text); got.Code != tc.want {
				t.Fatalf("got %+v, want %q", got, tc.want)
			}
		})
	}
}

func TestSenderRules(t *testing.T) {
	d := NewCodeDetector(CodeRules{Senders: []SenderRule{
		{Sender: "example.com", Action: SenderDetect, Format: FormatAlphanumeric, Length: 6},
		{Sender: "shop.example.com", Action: SenderIgnore},
		{Sender: "login@shop.example.com", Action: SenderDetect, Format: FormatDigits, Length: 10},
		{Sender: "dash.test", Action: SenderDetect, Format: FormatAlphanumeric, Length: 8},
	}})
	for _, tc := range []struct {
		name, sender, subject, text, want string
		reason                            CodeReason
	}{
		{"own line without keyword", "a@example.com", "Sign in", "Hello\n\nab3xyz\n\nThanks", "ab3xyz", ReasonSenderRule},
		{"subdomain and case", "A@Mail.Example.COM", "", "Hi\nQWXTRP\n", "QWXTRP", ReasonSenderRule},
		{"letters in sentence after keyword", "a@example.com", "", "Your login code is QWXTRP.", "QWXTRP", ReasonSenderRule},
		{"ordinary words", "a@example.com", "News", "Thanks\nPlease review your booking today.", "", ReasonNone},
		{"other length falls back", "a@example.com", "", "Your verification code is 48291357.", "48291357", ReasonKeyword},
		{"more specific domain wins", "a@shop.example.com", "", "Your verification code is 482913.", "", ReasonSenderIgnored},
		{"address wins over domain", "login@shop.example.com", "", "1234567890", "1234567890", ReasonSenderRule},
		{"split code", "a@dash.test", "", "AB12-CD34", "AB12CD34", ReasonSenderRule},
		{"unrelated suffix", "a@notexample.com", "", "ab3xyz", "", ReasonNone},
		{"identifier on own line", "a@example.com", "", "#482913", "", ReasonNone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := d.Detect(tc.sender, tc.subject, tc.text); got.Code != tc.want || got.Reason != tc.reason {
				t.Fatalf("got %+v, want %q %s", got, tc.want, tc.reason)
			}
		})
	}
}

func TestExtractUsesSenderRuleAndKeepsValidity(t *testing.T) {
	d := NewCodeDetector(CodeRules{Senders: []SenderRule{{Sender: "example.com", Action: SenderDetect, Format: FormatAlphanumeric, Length: 5}}})
	raw := message("Content-Type: text/plain; charset=utf-8", "Use this to continue:\r\n\r\nK7Q2X\r\n\r\nThis code expires in 10 minutes.")
	got, err := d.Extract(strings.NewReader(raw), "a@example.com", "Welcome")
	if err != nil || got.Code != "K7Q2X" || got.CodeLifetime.Minutes() != 10 {
		t.Fatalf("%+v %v", got, err)
	}
}
