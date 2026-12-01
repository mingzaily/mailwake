package native

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mingzaily/mailwake/internal/coreidentity"
	"github.com/mingzaily/mailwake/internal/delivery"
	"github.com/mingzaily/mailwake/internal/event"
	"github.com/mingzaily/mailwake/internal/mail"
)

func TestPayloadLimitsPreserveSenderAndSignedReference(t *testing.T) {
	longName := strings.Repeat("通知\"\\<😀", 1000)
	longSubject := strings.Repeat("账单\"\\<😀", 1000)
	for _, tc := range []struct {
		name       string
		senderName string
		subject    string
		oversized  bool
	}{
		{"long subject", "通知中心", longSubject, false},
		{"long name", longName, "账单", false},
		{"long name and subject", longName, longSubject, false},
		{"oversized fixed sender", "通知中心", "账单", true},
	} {
		for _, kind := range []string{"notification", "activity"} {
			t.Run(tc.name+"/"+kind, func(t *testing.T) {
				service, identity, n := payloadFixture(t)
				n.SenderName, n.Subject = tc.senderName, tc.subject
				if tc.oversized {
					n.Sender = strings.Repeat("x", 2040) + "@example.org"
				}
				decoded, raw, err := encodedPlaintext(t, service, identity, kind, n)
				if tc.oversized {
					var failure *delivery.Failure
					if !errors.As(err, &failure) || failure.Code != "native_payload_too_large" || failure.Retryable {
						t.Fatalf("fixed-field failure: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if len(raw) > 2032 || !utf8.Valid(raw) {
					t.Fatalf("payload budget or encoding: %d bytes", len(raw))
				}
				if decoded.V != 1 || decoded.Sender != n.Sender || decoded.MailboxID != n.MailboxID || decoded.Account != n.Account || decoded.Folder != n.Folder || decoded.Code != n.Code || decoded.ReceivedAt != n.ReceivedAt.UTC().Format(time.RFC3339Nano) {
					t.Fatalf("fixed fields changed: %+v", decoded)
				}
				ref := decoded.MessageRef
				if ref == nil || ref.CoreID != identity.ID || ref.MailboxID != n.MailboxID || ref.AccountID != n.AccountID || ref.Folder != n.Folder || ref.Location != *n.Location {
					t.Fatalf("message reference changed: %+v", ref)
				}
				if err := service.identity.VerifyMessageReference(t.Context(), *ref); err != nil {
					t.Fatal(err)
				}
				if decoded.SenderName == "" || !strings.HasPrefix(n.SenderName, decoded.SenderName) || !strings.HasPrefix(n.Subject, decoded.Subject) {
					t.Fatalf("truncated text is not an original prefix: %+v", decoded)
				}
				if tc.senderName == longName {
					if decoded.Subject != "" || len(decoded.SenderName) >= len(n.SenderName) {
						t.Fatal("long name must shorten after exhausting the subject")
					}
				} else if decoded.SenderName != n.SenderName || decoded.Subject == "" || len(decoded.Subject) >= len(n.Subject) {
					t.Fatal("long subject must shorten while preserving the name")
				}
			})
		}
	}
}

func payloadFixture(t *testing.T) (*Service, *coreidentity.Identity, event.Notification) {
	t.Helper()
	service, store := testService(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("payload construction contacted Relay")
		w.WriteHeader(500)
	})
	addDevice(t, store, "phone", vector(t).Encryption.PublicKey)
	identity, err := service.identity.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return service, identity, event.Notification{
		ID: "mail-event", MailboxID: "mailbox", AccountID: "account-identity", Account: "工作", Folder: "Clients",
		Sender: "sender@example.org", SenderName: "通知中心", Subject: "账单", Code: "482913",
		Location: &mail.Location{UIDValidity: 7, UID: 9}, ReceivedAt: time.Now(),
	}
}

// encodedPlaintext builds the ordinary notification or the activity for n and
// returns its decrypted notification plaintext and encoded bytes.
func encodedPlaintext(t *testing.T, service *Service, identity *coreidentity.Identity, kind string, n event.Notification) (plaintext, []byte, error) {
	t.Helper()
	var decoded plaintext
	if kind == "notification" {
		ref, err := identity.MessageReference(n)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := notificationPlainWithReference(n, ref)
		if err != nil {
			return decoded, nil, err
		}
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		return decoded, raw, nil
	}
	v := vector(t)
	devices, err := service.store.NativeDevices(t.Context())
	if err != nil || len(devices) != 1 {
		t.Fatalf("devices: %+v %v", devices, err)
	}
	pairing := devices[0].ID
	activities, err := service.planActivities(n, devices, identity, v.Audience)
	if err != nil {
		return decoded, nil, err
	}
	if len(activities) != 1 {
		t.Fatalf("activity count: %d", len(activities))
	}
	var request activityRequest
	if err := json.Unmarshal([]byte(activities[0].Request), &request); err != nil {
		t.Fatal(err)
	}
	context, err := json.Marshal([]any{"mailwake-activity-v1", pairing, n.ID, "start", n.ID, request.ReceivedAt, request.ExpiresAt, request.UpdatedAt})
	if err != nil {
		t.Fatal(err)
	}
	contextID := hash(context)
	if err := coreidentity.Verify(identity.PublicKey, request.Signature, contentText(v.Audience, pairing, contextID, request.Envelope)); err != nil {
		t.Fatal(err)
	}
	raw := decryptNotification(t, v, pairing, contextID, request.Envelope)
	var content activityContent
	if err := json.Unmarshal(raw, &content); err != nil {
		t.Fatal(err)
	}
	return content.Notification, raw, nil
}

func TestPayloadLimitsReduceRecipientsFromTheEnd(t *testing.T) {
	// Five distinct addresses at the 254-byte per-address limit.
	var longest []string
	for i := range mail.MaxRecipients {
		longest = append(longest, fmt.Sprintf("%c%s@%s", 'a'+i, strings.Repeat("l", 63), strings.Repeat("d", mail.MaxRecipientBytes-65)))
	}
	longName := strings.Repeat("通知\"\\<😀", 1000)
	longSubject := strings.Repeat("账单\"\\<😀", 1000)
	for _, tc := range []struct {
		name                string
		senderName, subject string
		padSender           bool
		recipients          int
		fullText            bool
	}{
		{"five longest with typical text", "通知中心", "Your statement is ready", false, 5, true},
		{"long subject and name keep the first", longName, longSubject, false, 1, false},
		{"near-limit fixed fields omit recipients", "", "", true, 0, true},
	} {
		for _, kind := range []string{"notification", "activity"} {
			t.Run(tc.name+"/"+kind, func(t *testing.T) {
				service, identity, n := payloadFixture(t)
				n.SenderName, n.Subject = tc.senderName, tc.subject
				if tc.padSender {
					// Fixed fields alone use 1900 bytes, leaving too little room for one address.
					_, fixed, err := encodedPlaintext(t, service, identity, kind, n)
					if err != nil {
						t.Fatal(err)
					}
					n.Sender = strings.Repeat("x", 1900-len(fixed)) + n.Sender
				}
				n.Recipients = longest
				decoded, raw, err := encodedPlaintext(t, service, identity, kind, n)
				if err != nil {
					t.Fatal(err)
				}
				if len(raw) > maxPlaintextBytes {
					t.Fatalf("payload budget: %d bytes", len(raw))
				}
				if !slices.Equal(decoded.Recipients, longest[:tc.recipients]) {
					t.Fatalf("recipients: %d of %d", len(decoded.Recipients), len(longest))
				}
				if tc.fullText != (decoded.Subject == n.Subject && decoded.SenderName == n.SenderName) {
					t.Fatalf("text: %q %q", decoded.SenderName, decoded.Subject)
				}
				if tc.recipients == 0 && strings.Contains(string(raw), "recipients") {
					t.Fatal("empty recipients must be omitted")
				}
				if decoded.Sender != n.Sender || decoded.Code != n.Code || decoded.MessageRef == nil {
					t.Fatalf("fixed fields changed: %+v", decoded)
				}
			})
		}
	}
}
