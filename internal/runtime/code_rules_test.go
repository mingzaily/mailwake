package runtime

import (
	"io"
	"log/slog"
	"testing"

	"github.com/mingzaily/mailwake/internal/content"
	"github.com/mingzaily/mailwake/internal/delivery"
	"github.com/mingzaily/mailwake/internal/fault"
	"github.com/mingzaily/mailwake/internal/mail"
	"github.com/mingzaily/mailwake/internal/settings"
)

func TestCodeRulesApplyImmediatelyAndSurviveRestart(t *testing.T) {
	factory := func(settings.Mailbox) mail.Source { return codeRequestSource{requests: make(chan bool)} }
	m, store, dir := managerFixture(t, factory)
	detect := func(m *Manager) string { return m.codeDetector.Load().Detect("a@x.test", "", "口令 482913").Code }
	if detect(m) != "" || m.CodeRules().Revision != 0 {
		t.Fatal("rules applied before saving")
	}
	rules := content.CodeRules{Keywords: []string{"口令"}}
	if match, err := m.TestCodeRules(rules, "", "", "口令\r\n482913"); err != nil || match.Code != "482913" || detect(m) != "" {
		t.Fatal("test changed active rules or missed the code", match, err)
	}
	saved, err := m.UpdateCodeRules(t.Context(), settings.CodeRules{CodeRules: rules})
	if err != nil || saved.Revision != 1 || detect(m) != "482913" {
		t.Fatal(saved, err)
	}
	if _, err := m.UpdateCodeRules(t.Context(), settings.CodeRules{}); fault.From(err, "").Code != "settings_conflict" || detect(m) != "482913" {
		t.Fatal("stale update changed active rules", err)
	}
	m.Close()
	vault, err := settings.OpenVault(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := newManager(t.Context(), store, vault, slog.New(slog.NewTextHandler(io.Discard, nil)), "", factory, func(settings.Delivery) delivery.Sender { return &countingSender{} })
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	if detect(restarted) != "482913" || restarted.CodeRules().Revision != 1 {
		t.Fatal("rules lost after restart")
	}
}
