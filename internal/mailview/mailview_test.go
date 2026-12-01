package mailview

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMessageOmitsRecipientsWhenEmpty(t *testing.T) {
	for _, tc := range []struct {
		recipients []string
		want       string
	}{
		{nil, ""},
		{[]string{}, ""},
		{[]string{"alias@example.test"}, `"recipients":["alias@example.test"]`},
	} {
		raw, err := json.Marshal(Message{Sender: "alerts@example.test", Recipients: tc.recipients})
		if err != nil {
			t.Fatal(err)
		}
		if tc.want == "" && strings.Contains(string(raw), "recipients") || tc.want != "" && !strings.Contains(string(raw), tc.want) {
			t.Fatalf("recipients encoding: %s", raw)
		}
	}
}
