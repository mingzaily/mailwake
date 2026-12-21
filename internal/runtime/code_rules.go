package runtime

import (
	"context"

	"github.com/mingzaily/mailwake/internal/content"
	"github.com/mingzaily/mailwake/internal/fault"
	"github.com/mingzaily/mailwake/internal/settings"
)

// loadCodeRules runs before any mailbox starts. Invalid saved rules leave the built-in
// detection active until the owner saves again.
func (m *Manager) loadCodeRules(ctx context.Context) error {
	rules, err := m.settings.LoadCodeRules(ctx)
	if err != nil {
		if fault.From(err, "database_unavailable").Code != "configuration_invalid" {
			return err
		}
		m.log.Warn("Stored configuration is invalid", "mailbox_id", "", "code", "configuration_invalid")
	}
	m.applyCodeRules(rules)
	return nil
}

func (m *Manager) applyCodeRules(rules settings.CodeRules) {
	m.codeRules = rules
	m.codeDetector.Store(content.NewCodeDetector(rules.CodeRules))
}

func (m *Manager) CodeRules() settings.CodeRules {
	m.codeRulesMu.RLock()
	defer m.codeRulesMu.RUnlock()
	return m.codeRules
}

// UpdateCodeRules applies to batches read after it returns; saved events stay unchanged.
func (m *Manager) UpdateCodeRules(ctx context.Context, input settings.CodeRules) (settings.CodeRules, error) {
	rules, err := settings.NormalizeCodeRules(input.CodeRules)
	if err != nil {
		return settings.CodeRules{}, err
	}
	m.codeRulesMu.Lock()
	defer m.codeRulesMu.Unlock()
	if err := m.settings.SaveCodeRules(ctx, rules, input.Revision); err != nil {
		return settings.CodeRules{}, err
	}
	next := settings.CodeRules{Revision: input.Revision + 1, CodeRules: rules}
	m.applyCodeRules(next)
	m.log.Info("Verification code rules updated", "mailbox_id", "", "revision", next.Revision, "count", len(rules.Keywords)+len(rules.Senders))
	return next, nil
}

// TestCodeRules checks unsaved rules against a pasted message and stores neither.
func (m *Manager) TestCodeRules(rules content.CodeRules, sender, subject, text string) (content.CodeMatch, error) {
	rules, err := settings.NormalizeCodeRules(rules)
	if err != nil {
		return content.CodeMatch{}, err
	}
	return content.NewCodeDetector(rules).Detect(sender, subject, content.Normalize(text)), nil
}
