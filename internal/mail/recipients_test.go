package mail

import (
	"slices"
	"strings"
	"testing"
)

func TestRecipientsKeepOrderDeduplicateAndCap(t *testing.T) {
	got := Recipients([]string{"Alias@Example.org", "team@example.org", "alias@example.ORG", "", "b@example.org", "c@example.org", "d@example.org", "e@example.org"})
	want := []string{"Alias@Example.org", "team@example.org", "b@example.org", "c@example.org", "d@example.org"}
	if !slices.Equal(got, want) {
		t.Fatalf("recipients: %q", got)
	}
}

func TestRecipientsSkipInvalidAndOversizedAddresses(t *testing.T) {
	longest := strings.Repeat("a", 64) + "@" + strings.Repeat("b", MaxRecipientBytes-65)
	got := Recipients([]string{
		"", "@example.org", "user@", "no-at-sign", "two words@example.org", "line\r\n@example.org",
		"rtl‮@example.org", "<user@example.org>", "bad\xff@example.org",
		strings.Repeat("a", MaxRecipientBytes) + "@example.org", longest, "用户@例子.中国",
	})
	if !slices.Equal(got, []string{longest, "用户@例子.中国"}) {
		t.Fatalf("recipients: %q", got)
	}
	if Recipients(nil) != nil || Recipients([]string{"invalid"}) != nil {
		t.Fatal("empty recipients must be nil")
	}
}
