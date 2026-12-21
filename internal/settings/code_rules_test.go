package settings

import (
	"strings"
	"testing"

	"github.com/mingzaily/mailwake/internal/content"
	"github.com/mingzaily/mailwake/internal/fault"
	"github.com/mingzaily/mailwake/internal/storage"
)

func detectRule(sender, format string, length int) content.SenderRule {
	return content.SenderRule{Sender: sender, Action: content.SenderDetect, Format: format, Length: length}
}

func TestCodeRulesAreNormalized(t *testing.T) {
	got, err := NormalizeCodeRules(content.CodeRules{Keywords: []string{" Magic   number ", "magic NUMBER", "口令"},
		Senders: []content.SenderRule{detectRule(" @Example.COM ", content.FormatDigits, 6), {Sender: "a@b.test", Action: content.SenderIgnore, Format: "digits", Length: 6}}})
	if err != nil || len(got.Keywords) != 2 || got.Keywords[0] != "Magic number" || got.Senders[0].Sender != "example.com" ||
		got.Senders[1] != (content.SenderRule{Sender: "a@b.test", Action: content.SenderIgnore}) {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestInvalidCodeRulesAreRejected(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		rules      content.CodeRules
	}{
		{"short keyword", "code_rule_keyword_invalid", content.CodeRules{Keywords: []string{"a"}}},
		{"long keyword", "code_rule_keyword_invalid", content.CodeRules{Keywords: []string{strings.Repeat("a", 65)}}},
		{"keyword without letters", "code_rule_keyword_invalid", content.CodeRules{Keywords: []string{"123"}}},
		{"too many keywords", "code_rules_limit_exceeded", content.CodeRules{Keywords: make([]string, 51)}},
		{"too many senders", "code_rules_limit_exceeded", content.CodeRules{Senders: make([]content.SenderRule, 101)}},
		{"bare label", "code_rule_sender_invalid", content.CodeRules{Senders: []content.SenderRule{detectRule("localhost", "digits", 6)}}},
		{"two at signs", "code_rule_sender_invalid", content.CodeRules{Senders: []content.SenderRule{detectRule("a@b@c.test", "digits", 6)}}},
		{"wildcard", "code_rule_sender_invalid", content.CodeRules{Senders: []content.SenderRule{detectRule("*.c.test", "digits", 6)}}},
		{"duplicate", "code_rule_sender_duplicate", content.CodeRules{Senders: []content.SenderRule{detectRule("c.test", "digits", 6), detectRule("C.test", "digits", 8)}}},
		{"length", "code_rule_shape_invalid", content.CodeRules{Senders: []content.SenderRule{detectRule("c.test", "digits", 13)}}},
		{"format", "code_rule_shape_invalid", content.CodeRules{Senders: []content.SenderRule{detectRule("c.test", "regex", 6)}}},
		{"action", "code_rule_shape_invalid", content.CodeRules{Senders: []content.SenderRule{{Sender: "c.test", Action: "drop"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NormalizeCodeRules(tc.rules); fault.From(err, "").Code != tc.code {
				t.Fatal(err)
			}
		})
	}
}

func TestCodeRulesPersistByRevisionAndRecoverFromInvalidData(t *testing.T) {
	store, err := storage.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	vault, err := OpenVault(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(store, vault)
	if got, err := repo.LoadCodeRules(t.Context()); err != nil || got.Revision != 0 || got.Keywords == nil || got.Senders == nil {
		t.Fatalf("%+v %v", got, err)
	}
	rules := content.CodeRules{Keywords: []string{"口令"}, Senders: []content.SenderRule{}}
	for _, revision := range []int64{0, 1} {
		if err := repo.SaveCodeRules(t.Context(), rules, revision); err != nil {
			t.Fatal(err)
		}
		if err := repo.SaveCodeRules(t.Context(), content.CodeRules{}, revision); fault.From(err, "").Code != "settings_conflict" {
			t.Fatal("stale save accepted", err)
		}
	}
	if got, err := repo.LoadCodeRules(t.Context()); err != nil || got.Revision != 2 || got.Keywords[0] != "口令" {
		t.Fatalf("%+v %v", got, err)
	}
	if err := repo.SaveCodeRules(t.Context(), content.CodeRules{Keywords: []string{"x"}}, 2); err != nil {
		t.Fatal(err)
	}
	got, err := repo.LoadCodeRules(t.Context())
	if fault.From(err, "").Code != "configuration_invalid" || got.Revision != 3 || len(got.Keywords) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
}
