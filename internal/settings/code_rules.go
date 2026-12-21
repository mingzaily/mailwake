package settings

import (
	"context"
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mingzaily/mailwake/internal/content"
	"github.com/mingzaily/mailwake/internal/fault"
)

const (
	codeRulesName      = "code_rules"
	maxCodeKeywords    = 50
	maxCodeSenderRules = 100
)

// CodeRules are the owner's verification code rules with their saved revision.
type CodeRules struct {
	Revision int64 `json:"revision"`
	content.CodeRules
}

// NormalizeCodeRules returns the canonical form that detection and storage use.
func NormalizeCodeRules(input content.CodeRules) (content.CodeRules, error) {
	rules := content.CodeRules{Keywords: []string{}, Senders: []content.SenderRule{}}
	if len(input.Keywords) > maxCodeKeywords || len(input.Senders) > maxCodeSenderRules {
		return rules, fault.New("code_rules_limit_exceeded")
	}
	seen := make(map[string]bool)
	for _, keyword := range input.Keywords {
		keyword = strings.Join(strings.Fields(keyword), " ")
		if length := utf8.RuneCountInString(keyword); length < 2 || length > 64 || !strings.ContainsFunc(keyword, unicode.IsLetter) {
			return rules, fault.New("code_rule_keyword_invalid")
		}
		if key := strings.ToLower(keyword); !seen[key] {
			seen[key] = true
			rules.Keywords = append(rules.Keywords, keyword)
		}
	}
	clear(seen)
	for _, rule := range input.Senders {
		rule.Sender = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(rule.Sender)), "@")
		if !validSender(rule.Sender) {
			return rules, fault.New("code_rule_sender_invalid")
		}
		if seen[rule.Sender] {
			return rules, fault.New("code_rule_sender_duplicate")
		}
		seen[rule.Sender] = true
		switch rule.Action {
		case content.SenderIgnore:
			rule.Format, rule.Length = "", 0
		case content.SenderDetect:
			if rule.Format != content.FormatDigits && rule.Format != content.FormatAlphanumeric ||
				rule.Length < content.MinCodeLength || rule.Length > content.MaxCodeLength {
				return rules, fault.New("code_rule_shape_invalid")
			}
		default:
			return rules, fault.New("code_rule_shape_invalid")
		}
		rules.Senders = append(rules.Senders, rule)
	}
	return rules, nil
}

// validSender accepts one address or one domain with at least two labels.
func validSender(sender string) bool {
	if len(sender) > 254 || strings.ContainsFunc(sender, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune("<>\"',;:/\\*", r)
	}) {
		return false
	}
	domain := sender
	if local, rest, address := strings.Cut(sender, "@"); address {
		if local == "" {
			return false
		}
		domain = rest
	}
	labels := strings.Split(domain, ".")
	for _, label := range labels {
		if label == "" || strings.Contains(label, "@") {
			return false
		}
	}
	return len(labels) >= 2
}

// LoadCodeRules returns empty rules before the first save. Unreadable rules keep their
// revision beside configuration_invalid, so saving again repairs them.
func (r *Repository) LoadCodeRules(ctx context.Context) (CodeRules, error) {
	empty := CodeRules{CodeRules: content.CodeRules{Keywords: []string{}, Senders: []content.SenderRule{}}}
	record, err := r.store.ConfigurationRecord(ctx, codeRulesName)
	if err != nil || record.Encrypted == nil {
		return empty, err
	}
	empty.Revision = record.Revision
	data, err := r.vault.Open(codeRulesName, record.Encrypted)
	if err != nil {
		return empty, err
	}
	var saved content.CodeRules
	if json.Unmarshal(data, &saved) != nil {
		return empty, fault.New("configuration_invalid")
	}
	rules, err := NormalizeCodeRules(saved)
	if err != nil {
		return empty, fault.New("configuration_invalid")
	}
	return CodeRules{Revision: record.Revision, CodeRules: rules}, nil
}

// SaveCodeRules stores normalized rules if the saved revision still equals revision.
func (r *Repository) SaveCodeRules(ctx context.Context, rules content.CodeRules, revision int64) error {
	encrypted, err := r.encrypt(codeRulesName, rules)
	if err != nil {
		return err
	}
	return r.store.SaveConfigurationRevision(ctx, codeRulesName, encrypted, revision)
}
