package imap

import (
	"fmt"
	"testing"

	"github.com/mingzaily/mailwake/internal/content"
)

func TestPollAppliesCurrentSenderRules(t *testing.T) {
	raw := "Subject: Welcome\r\n\r\nK7Q2X\r\n"
	fetch := func(uid int) string {
		return fmt.Sprintf("* %d FETCH (UID %d BODY[]<0> {%d}\r\n%s ENVELOPE (NIL \"Welcome\" ((NIL NIL \"login\" \"example.com\")) NIL NIL NIL NIL NIL NIL NIL) INTERNALDATE \"15-Oct-2026 03:25:33 +0000\" RFC822.SIZE %d)\r\n", uid, uid, len(raw), raw, len(raw))
	}
	s := metadataSession(t, fetch(1), fetch(1))
	var detector *content.CodeDetector
	s.codeDetector = func() *content.CodeDetector { return detector }
	for _, want := range []string{"", "K7Q2X"} {
		batch, err := s.Poll(t.Context(), `{"validity":1,"next":1}`, true)
		if err != nil || len(batch.Messages) == 0 || batch.Messages[0].Code != want {
			t.Fatalf("want %q: %+v %v", want, batch, err)
		}
		detector = content.NewCodeDetector(content.CodeRules{Senders: []content.SenderRule{{Sender: "example.com", Action: content.SenderDetect, Format: content.FormatAlphanumeric, Length: 5}}})
	}
}
