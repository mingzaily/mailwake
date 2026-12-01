package mail

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxRecipients bounds the addresses carried with one message.
	MaxRecipients = 5
	// MaxRecipientBytes is the RFC 5321 forward-path limit for one address.
	MaxRecipientBytes = 254
)

// Recipients returns the first MaxRecipients distinct valid addresses in input
// order. Callers pass the To addresses followed by the Cc addresses. Addresses
// compare case-insensitively; the first spelling wins. Invalid or oversized
// addresses are skipped. The result is nil when no address qualifies.
func Recipients(addresses []string) []string {
	var out []string
	for _, address := range addresses {
		if len(out) == MaxRecipients {
			break
		}
		if !validRecipient(address) || containsFold(out, address) {
			continue
		}
		out = append(out, address)
	}
	return out
}

// validRecipient accepts a display-safe addr-spec with a non-empty local part
// and domain. Whitespace, control and bidirectional formatting characters
// make the address unsuitable for display and are rejected rather than removed.
func validRecipient(address string) bool {
	at := strings.LastIndexByte(address, '@')
	if len(address) > MaxRecipientBytes || at <= 0 || at == len(address)-1 || !utf8.ValidString(address) {
		return false
	}
	for _, r := range address {
		if unicode.IsSpace(r) || HiddenFormatting(r) || r == '<' || r == '>' {
			return false
		}
	}
	return true
}

func containsFold(values []string, value string) bool {
	for _, v := range values {
		if strings.EqualFold(v, value) {
			return true
		}
	}
	return false
}

// HiddenFormatting reports control and bidirectional formatting characters,
// which can hide or reorder displayed mail metadata.
func HiddenFormatting(r rune) bool {
	return unicode.IsControl(r) || r == 0x061c || r == 0x200e || r == 0x200f || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069)
}
