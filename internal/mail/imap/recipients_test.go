package imap

import (
	"slices"
	"strings"
	"testing"
	"time"

	protocol "github.com/emersion/go-imap/v2"
	"github.com/mingzaily/mailwake/internal/mail"
)

const recipientHeaders = "From: Alerts <sender@example.org>\r\n" +
	"To: Alias <alias@example.org>, Team: member@example.org, ALIAS@example.org;\r\n" +
	"Cc: copy@example.org, Undisclosed recipients:;, alias@EXAMPLE.org, fourth@example.org, fifth@example.org, sixth@example.org\r\n" +
	"Subject: hello\r\n\r\nbody"

var wantRecipients = []string{"alias@example.org", "member@example.org", "copy@example.org", "fourth@example.org", "fifth@example.org"}

func TestRealtimeMessagesCarryToThenCcRecipients(t *testing.T) {
	for _, tc := range []struct {
		header string
		want   []string
	}{
		{recipientHeaders, wantRecipients},
		{"From: sender@example.org\r\nSubject: hello\r\n\r\nbody", nil},
	} {
		source, user := fixture(t)
		watcher, err := source.Open(t.Context(), "Clients")
		if err != nil {
			t.Fatal(err)
		}
		baseline, err := watcher.Poll(t.Context(), "", false)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := user.Append("Clients", strings.NewReader(tc.header), &protocol.AppendOptions{}); err != nil {
			t.Fatal(err)
		}
		batch, err := watcher.Poll(t.Context(), baseline.Checkpoint, false)
		watcher.Close()
		if err != nil || len(batch.Messages) != 1 {
			t.Fatalf("batch: %+v %v", batch, err)
		}
		if got := batch.Messages[0].Recipients; !slices.Equal(got, tc.want) || (tc.want == nil) != (got == nil) {
			t.Fatalf("recipients: %q", got)
		}
	}
}

func TestHistoryMessagesCarryToThenCcRecipients(t *testing.T) {
	source, user := fixture(t)
	history := budgetedHistory(t, source)
	end := time.Now().UTC()
	if _, err := user.Append("Clients", strings.NewReader(recipientHeaders), &protocol.AppendOptions{Time: end.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := user.Append("Clients", strings.NewReader("From: sender@example.org\r\nSubject: none\r\n\r\nbody"), &protocol.AppendOptions{Time: end.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	batch, err := history.ReadHistory(t.Context(), "Clients", mail.HistoryScan{Start: end.Add(-24 * time.Hour), End: end, Limit: 10})
	if err != nil || len(batch.Messages) != 2 {
		t.Fatalf("history: %+v %v", batch, err)
	}
	// Items arrive in descending UID order.
	if got := batch.Messages[1].Recipients; !slices.Equal(got, wantRecipients) {
		t.Fatalf("recipients: %q", got)
	}
	if got := batch.Messages[0].Recipients; got != nil {
		t.Fatalf("absent recipients: %q", got)
	}
}
