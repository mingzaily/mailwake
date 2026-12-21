package httpapi

import (
	"context"

	"github.com/mingzaily/mailwake/internal/content"
	"github.com/mingzaily/mailwake/internal/coreidentity"
	"github.com/mingzaily/mailwake/internal/engine"
	"github.com/mingzaily/mailwake/internal/fault"
	"github.com/mingzaily/mailwake/internal/mail"
	"github.com/mingzaily/mailwake/internal/mailview"
	"github.com/mingzaily/mailwake/internal/settings"
)

type Monitor interface {
	Status() []engine.FolderStatus
	Subscriptions() mail.Subscriptions
	UpdateSubscriptions(context.Context, mail.Subscriptions) (mail.Subscriptions, error)
}
type FolderSource interface {
	Folders(context.Context) (*mail.FolderDiscovery, error)
}

// Focused transport tests provide their own monitor and discovery behavior.
type testRuntime struct {
	monitor Monitor
	source  FolderSource
	channel string
}

func newTestRuntime(channel string, monitor Monitor, source FolderSource) Runtime {
	return testRuntime{monitor, source, channel}
}
func (r testRuntime) Status() []engine.FolderStatus {
	if r.monitor == nil {
		return nil
	}
	return r.monitor.Status()
}
func (r testRuntime) Subscriptions(string) (mail.Subscriptions, error) {
	return r.monitor.Subscriptions(), nil
}
func (r testRuntime) UpdateSubscriptions(ctx context.Context, _ string, state mail.Subscriptions) (mail.Subscriptions, error) {
	return r.monitor.UpdateSubscriptions(ctx, state)
}
func (r testRuntime) Folders(ctx context.Context, _ string) (*mail.FolderDiscovery, error) {
	return r.source.Folders(ctx)
}
func (r testRuntime) Channel() string                { return r.channel }
func (testRuntime) Notices() map[string]*fault.Error { return nil }
func (r testRuntime) Mailboxes() []settings.MailboxView {
	result := []settings.MailboxView{}
	seen := map[string]bool{}
	for _, s := range r.Status() {
		if !seen[s.MailboxID] {
			result = append(result, settings.MailboxView{ID: s.MailboxID})
			seen[s.MailboxID] = true
		}
	}
	return result
}
func (testRuntime) Mailbox(id string) (settings.MailboxView, error) {
	return settings.MailboxView{ID: id}, nil
}
func (testRuntime) CreateMailbox(context.Context, settings.MailboxCreate) (settings.MailboxView, error) {
	return settings.MailboxView{}, fault.New("mailbox_required")
}
func (testRuntime) DeleteMailbox(context.Context, string) error {
	return fault.New("mailbox_not_found")
}
func (r testRuntime) DeliveryView() settings.DeliveryView {
	return settings.DeliveryView{Channel: r.channel}
}
func (testRuntime) UpdateMailbox(context.Context, string, settings.MailboxUpdate) error {
	return fault.New("mailbox_required")
}
func (testRuntime) TestMailbox(context.Context, string, settings.MailboxUpdate) (*mail.FolderDiscovery, error) {
	return nil, fault.New("mailbox_required")
}
func (testRuntime) TestSavedMailbox(context.Context, string) error {
	return fault.New("mailbox_required")
}
func (testRuntime) UpdateDelivery(context.Context, settings.DeliveryUpdate) error {
	return fault.New("delivery_test_failed")
}
func (testRuntime) DeleteDelivery(context.Context, int64) error {
	return fault.New("delivery_test_failed")
}
func (testRuntime) TestDelivery(context.Context, settings.DeliveryUpdate) error {
	return fault.New("delivery_test_failed")
}
func (testRuntime) TestSavedDelivery(context.Context) error {
	return fault.New("delivery_test_failed")
}

func (testRuntime) CodeRules() settings.CodeRules { return settings.CodeRules{} }
func (testRuntime) UpdateCodeRules(_ context.Context, rules settings.CodeRules) (settings.CodeRules, error) {
	return rules, nil
}
func (testRuntime) TestCodeRules(content.CodeRules, string, string, string) (content.CodeMatch, error) {
	return content.CodeMatch{}, nil
}

func (r testRuntime) ReadContent(context.Context, coreidentity.MessageReference) (mail.Body, error) {
	return mail.Body{Text: "test body"}, nil
}

func (r testRuntime) MarkRead(context.Context, coreidentity.MessageReference) error { return nil }

func (testRuntime) MailCapabilities(context.Context) (mailview.Capabilities, error) {
	return mailview.Capabilities{CoreID: "test-core", MailHistory: mailview.HistoryCapability{Version: 1, WindowDays: 30, MaxPageSize: 100}, MailHealth: mailview.HealthCapability{Version: 1}}, nil
}
func (testRuntime) MailFolders(context.Context, mailview.Reader, int, string) (mailview.Page[mailview.Folder], error) {
	return mailview.Page[mailview.Folder]{CoreID: "test-core", Items: []mailview.Folder{}, Complete: true}, nil
}
func (testRuntime) MailHealth(context.Context, mailview.Reader, int, string) (mailview.Page[mailview.Health], error) {
	return mailview.Page[mailview.Health]{CoreID: "test-core", Items: []mailview.Health{}, Complete: true}, nil
}
func (testRuntime) MailMessages(context.Context, mailview.Reader, mailview.MessageRequest) (mailview.Messages, error) {
	return mailview.Messages{Page: mailview.Page[mailview.Message]{CoreID: "test-core", Items: []mailview.Message{}, Complete: true}}, nil
}
