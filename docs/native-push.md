# Native push and App integration

[Contributor documentation](README.md) · [User guides](https://mailwake.oritx.com/en/docs/)

## Mailwake App notifications

Core uses the official production Relay (`https://notify.mailwake.oritx.com`) when `MAILWAKE_RELAY_URL` is unset or empty. Set the variable to `https://notify-sandbox.mailwake.oritx.com` for sandbox testing or your own HTTPS Relay origin (loopback HTTP is supported for local development). The Web App authorization surface creates a five-minute, single-use pairing credential. The App confirms the Core fingerprint before acceptance. User steps live in the [connection guide](https://mailwake.oritx.com/en/docs/connect-app/). The iOS App implements pairing and notification-extension decryption. Production APNs delivery and device display have separate acceptance results.

The management API exposes `POST /api/v1/native/pairings` (201, including the only management response containing the pairing URI), `GET /api/v1/native/pairings/:id`, `GET /api/v1/native/devices` and `DELETE /api/v1/native/devices/:pairing_id`. These use the existing administrator authentication and CSRF protection. At most three pairings may wait at once; active and waiting pairings, plus selected devices awaiting revocation cleanup, reserve a total of sixteen device slots. Dates use UTC RFC3339; the URI's `exp` and signed timestamps use integer Unix seconds.

Core verifies Relay audience and environment at startup and before pairing, and binds them with the configured origin in encrypted configuration. The Core signing identity survives restart. Pairing tokens stay encrypted locally for at most the pairing lifetime; Core locks the verified device identity and both public keys before revealing the token to Relay in the final pairing request. Completed, failed and expired pairings clear the temporary token. Relay device names are display-only. Removing a phone revokes it locally first, so no further notifications are sent, then deletes the pairing at Relay; failed calls are retried with backoff until Relay confirms or reports the pairing gone. A waiting pairing that never selected a device is simply deleted.

Switching from sandbox to production requires pairing your phones again. When `native_environment_mismatch` appears after changing the Relay address, audience or environment:

1. Stop Core and keep the same `MAILWAKE_DATA_DIR` (including `secret.key`).
2. Run `./bin/mailwake admin reset-native-push` in an interactive terminal and type `reset-native-push` to confirm. For Docker, use `docker compose stop core`, then `docker compose run --rm -it core admin reset-native-push`.
3. Wait for the command to confirm zero unresolved targets, then set `MAILWAKE_RELAY_URL` to the new Relay, start Core and pair your phones again.

The command acquires the data-directory lock and deletes every paired device at the saved old Relay. If the old Relay is unreachable, pairings and the old binding are kept; run the command again once it is reachable. When all pairings are gone, one transaction clears the Relay binding, local pairings and pending native work. The Core signing key and fingerprint and ordinary-channel history are kept.

Before creating a pairing code, Core compares its clock with the HTTP `Date` from Relay `/v1/info`. A difference above 120 seconds returns `clock_skew` with the approximate difference and NTP guidance. Request timestamps use the measured offset within this tolerance; the signature format stays the same.

Select **Mailwake App** as the notification channel. Native events always include sender and subject, encrypted for the active phone selected by `native_pairing_id`. New notifications and tests use this target; retries retain the original device plan. The third-party preview preference is preserved. Notification plaintext contains version, optional stable mailbox_id, account label, folder, sender, optional sender_name, optional recipients, subject and received time. `sender` is the first From mailbox address; `sender_name` is its MIME-decoded display name and is omitted when empty. Both ordinary notifications and verification-code activities carry this field. Names come from the message header; domain inference and provider contacts stay outside this path. Native notifications also include `code` when [detection](html-content.md#verification-code-detection) finds a verification code. Only Native reads message content, using `BODY.PEEK[]` limited to the first 256 KiB; truncated messages or MIME parsing failures leave the code empty. Bodies stay in memory during detection and are excluded from storage, logs and notifications. To fit the 2032-byte JSON limit, Core removes recipients from the end down to the first, truncates subject, then sender_name, at Unicode boundaries, and finally removes the first recipient. The complete sender address, code and signed reference are preserved. Oversized fixed fields produce `native_payload_too_large`.

Core stores each device's envelope before sending and reuses it on retry or restart. Once a native event starts, its device plan and channel stay fixed through retries. Core `accepted` means every target was accepted by Relay; per-phone records show APNs outcomes after checks scheduled for 10 and 60 seconds after Relay acceptance. These schedules survive restart and overdue checks run when Core resumes. A phone's `accepted` still does not prove display. When Relay returns `pairing_revoked` on submission, or reports a cancelled delivery with that reason, Core marks the device as unpaired with an observation time and cancels its unsent tasks. The Phones list retains the device until an administrator removes it. Revoking the selected native target resets the channel to unconfigured and pauses delivery until the administrator chooses a target again.

Native terminal records clear delivery plaintext, encrypted envelopes and signatures; the administrator history retains the limited summary defined in [Storage](storage.md#outbox-payloads-and-history). Native failed events therefore support diagnosis rather than manual replay. Third-party manual retry remains available. Device status records are removed with their parent outbox record. The Relay's production APNs credentials and iOS device display require separate acceptance; the local end-to-end harness uses an explicit APNs HTTP test double.

The [Core integration guide](../internal/appmanagement/README.md) defines the interfaces with Relay and the App. Core tests use public synthetic vectors in `internal/native/testdata/test-vectors.json` and `internal/appmanagement/testdata/`.
## Read-only message content and verification-code activities

Native notifications carry a Core-signed message reference containing the Core, mailbox, folder, UIDVALIDITY and UID. The owner grants `content` separately for all currently subscribed folders on this Core. Configuration scopes and standalone native pairing retain their own boundaries.

The App calls `POST /api/v1/app/content` over the confirmed HTTPS address with its device-bound controller credential and explicit owner content permission. Reading is free and uses a non-watcher connection from the mailbox budget. Core returns bounded plain text and optional sanitized HTML; the App controls remote image loading. [HTML content](html-content.md) owns MIME selection, read/response limits, error semantics and real-mail acceptance steps. Bodies and images stay in request memory, outside persistent history and diagnostics.

Verification-code events create independent encrypted notification and activity plans in one transaction. Activity failure leaves ordinary notification state unchanged; activities use the explicit code expiry when present, capped at one hour after received_at; unknown validity uses a 600-second presentation window. See [App management](../internal/appmanagement/README.md) for authorization and `internal/appmanagement/testdata/` for public signature vectors.

## Pairing revocation synchronization

Core independently checks established pairings with signed `GET /v1/pairings/:id`. It reads at most 16 local active pairings, checks one per 5-second tick and checks each pairing at most once per minute, oldest due first. With fast successful responses, a round takes about 60–80 seconds; the foreground console refreshes within another 5 seconds. An untouched notification form follows the refreshed settings. A form with edits preserves its draft and shows a conflict; the user explicitly reloads to adopt the latest settings. Serial requests use the existing 15-second HTTP timeout, so network latency extends a round. Waiting invitations retain their separate 3-second poll.

Responses must match the pairing ID, device ID and encryption key. `200 status: revoked`, `404 not_found` and `410 pairing_revoked` confirm revocation. Timeouts, transport errors, 429, 5xx, authentication failures, malformed responses and unknown states preserve authorization and settings. Starting when response processing finishes, failures pause the established-pairing poller for 30, 60, 120, 240, 480 and then 900 seconds; a longer Retry-After takes precedence, capped at 24 hours. The per-pairing one-minute interval also applies. Success restores the normal schedule. This schedule lives in memory and restarts on the first 5-second tick; queued Web unlink retries retain their existing persisted schedule.

Web unlink, observed Relay revocation and explicit delivery revocation share one transaction: revoke the pairing, cancel unsent native notifications and clear their ciphertext, and finish unsent code activities. If the current channel is native and its target matches, the transaction also writes `channel: ""`, `native_pairing_id: ""`, the enqueue preview policy and the incremented configuration revision. Runtime policy follows the committed configuration. Other targets, third-party credentials and preferences, management authorization and history remain intact. Observed revoked pairings stay visible; Web unlink removes the pairing record after Relay confirms deletion.

Revocation and notification saves share a configuration lock and revision check. A new target saved first survives revocation of the old target. If revocation commits first, a stale save returns `409 settings_conflict`; read the new revision before saving again. Repeated observations preserve the revision and first revocation time. Restart restores the committed pairing and configuration together. An unconfigured channel pauses the queue under the existing delivery rules.

Manual acceptance: select a paired phone, note the settings revision, remove the outpost in iOS while no mail arrives, and verify the revoked device plus empty channel/target within roughly 80 seconds of healthy Relay service. Restart Core and verify the same API and Web state. Repeat while switching to another phone or Bark, with a temporary Relay outage, with Web unlink, and with an explicit delivery revocation. Outages preserve configuration until a definitive response arrives after backoff.

## Local identity ownership

`internal/application` supplies Native delivery with the shared `internal/coreidentity.Store`. App invitation creation and body-reference verification use that store directly and work with Relay disabled. Identity persistence retains the `native.identity` configuration name and authenticated-encryption context. Native reset retains this identity and the independent App management grants.

### Activity submission retry

Core reads at most 32 due activity submissions per delivery poll, ordered by the persisted next-attempt time and business identity. Transient transport errors, HTTP 429 and 5xx retry after 30, 60, 120, 240 and then 300 seconds, measured from response completion. A longer Relay `Retry-After` takes precedence. The retry deadline and failure count survive restart; retries reuse the original encrypted request and expiry. Relay metadata discovery follows the same delay when it fails transiently.

Expired submissions and failures whose next attempt would reach or exceed the activity expiry finish locally and clear their encrypted request. Permanent submission failures finish immediately. Shutdown cancellation leaves pending work available for recovery. Activity retries and terminal outcomes preserve ordinary notification delivery state.

## Sender and recipient fields for clients

```json
{
  "v": 1,
  "mailbox_id": "mbx_work",
  "account": "Work",
  "folder": "INBOX",
  "sender": "alerts@example.org",
  "sender_name": "通知中心",
  "recipients": ["billing@example.net", "team@example.net"],
  "subject": "Service update",
  "received_at": "2026-10-19T08:00:00Z"
}
```

For a From address without a name, the payload has `"sender": "alerts@example.org"` and omits `sender_name`. Clients decode the name as optional, retain both fields in local history, and use the address as the display fallback. A display name describes the sender; it provides no identity verification. The event and outbox retain the name under the same preview policy as the address. Third-party channel payloads retain their existing schema.

`recipients` lists the plain addresses (addr-spec, without display names) that the message was sent to, so clients can show which alias or address received it. Core takes the IMAP ENVELOPE To addresses, then Cc addresses, in header order, removes case-insensitive duplicates while keeping the first spelling, and keeps at most five. Group markers and addresses that are empty, longer than 254 bytes, missing a local part or domain, invalid UTF-8, or that contain whitespace, angle brackets, control or bidirectional formatting characters are skipped. Bcc is absent from delivered headers and never appears. An empty list omits the field. Ordinary notifications and verification-code activities both carry it, subject to the size rule above. Five 254-byte addresses add 1300 bytes, so with ordinary fixed fields (about 460 bytes for notifications and 620 bytes for activities) all five fit and ordinary subjects remain intact; longer subjects or names first reduce the list to its first address before text is shortened. Recipients follow the sender_name persistence and preview policy, stay out of logs and diagnostics, and are removed before third-party channel delivery.

Reading actions use the separate [mailbox read endpoint](html-content.md#mailbox-read-action). Body downloads remain read-only; opening a locally cached body also requires that action to synchronize the mailbox flag.

## Verification-code validity

The [content parser](html-content.md#verification-code-validity) owns recognized Chinese/English validity phrases and unknown-duration rules. The expiry uses the IMAP internal received time plus the parsed duration and persists with the event. Native notification plaintext and activity notification plaintext carry optional RFC3339 `code_expires_at`; third-party channel schemas stay unchanged. Activity identity binds the same expiry, with a one-hour presentation ceiling. Unknown email validity retains the 600-second activity window without claiming a real code expiry. The App retains the actual sender fields while using the mailbox label for its primary source display.


## Activity software keys and exclusive delivery

Active pairing polling reads optional `activity: {key,enabled,only,signature,version}` from Relay. The device signs newline-joined `mailwake-activity-key-v2`, Relay audience, device ID, base64url P-256 SPKI key, enabled (`1`/`0`), only (`1`/`0`), and a persistent positive decimal preference version. Core validates this proof with the device signing public key saved at pairing and persists the key, preference and version high-water. Versions below the saved high-water are rejected; missing capability clears the activity preference and retains its high-water. The initial valid proof establishes the first trusted version. The App counter follows its signing identity in Keychain, so reinstall with the same identity continues the counter and a new device identity starts at 1. Activity envelopes use the registered software key; ordinary notifications retain the original device encryption key.

For exclusive verification codes, Core submits the persisted activity with `wait_for_acceptance: true` and `activity_key`. Only an explicit `apns_status: accepted` response enables quiet or omitted ordinary delivery. Missing capability, stale keys, disabled preferences, unavailable tokens, rejected or unknown outcomes, queued responses and HTTP failures immediately use ordinary delivery. A restart resumes the saved ordinary plan and may duplicate a previously accepted activity. Ordinary delivery acceptance and activity acceptance use the same existing event completion lifecycle; omitted ordinary deliveries require no Relay polling. Pairing polling synchronizes preferences at most once per minute per pairing.

Migration `002_activity_keys.sql` adds activity_key, activity_only and activity_version to native_pairings. Migration `003_activity_notifications.sql` adds a controller preference and a pending-pull flag on native deliveries. Core upgrades released version-1 and version-2 databases to version 3 at startup and preserves existing pairings.

Unpairing retains the device activity key and preference, and only revokes the selected pairing. Relay persists the encryption key on each activity delivery. Both the first APNs response and idempotent replay require that saved key to match the current registration with exclusive delivery enabled; otherwise `apns_status: fallback_required` requests an ordinary notification. A replay cannot replace the saved encryption key by changing a request control field.

## Quiet notifications and device catch-up

With signed `activity_only` enabled, accepted activities normally continue through ordinary delivery with optional `quiet:true` inside the encrypted notification plaintext. The extension persists the message as usual and selects passive interruption with no sound. Older clients ignore the field and can alert normally. All other activity outcomes retain ordinary notification behavior.

`GET /api/v1/app/capabilities` advertises `activity_notifications:{version:1}`. The iOS app offers the **Omit** choice for duplicate notifications only when this device has a current management connection to a capable Core; choosing it also enables activity-only. Older Core versions retain their original activity-only behavior.

All following endpoints accept any current `mwac_` controller credential and return `Cache-Control:no-store`. They operate on this device's preference and existing push ciphertext, so they require no additional management or content scope. Body reads still require `content`. Controller and pairing device IDs are both the KeyID of the same device signing public key; record IDs and device names are independent.

- `GET /api/v1/app/native/notification-preferences` returns `200 {"omit_activity_notification":false}`.
- `PUT` on that path requires `{"omit_activity_notification":true}` (a required boolean) and returns the saved value with 200. The preference belongs to the controller; replacing or revoking its grant resets it. Clients clear it when disabling activity-only. Core consults it only after signed activity-only acceptance.
- `GET /api/v1/app/native/notifications` returns `200 {"items":[{"event_id":"…","pairing_id":"…","envelope":{},"content_signature":"…"}]}`. Each envelope uses the ordinary device encryption key and ordinary content signature, including its original event ID and Relay audience. At most 100 items are returned, ordered by acceptance time, event ID and pairing ID. On launch/foreground, clients verify and decrypt with the saved pairing trust, persist by `(pairing_id,event_id)`, acknowledge each saved item, then repeat until the array is empty. Reads preserve ciphertext for retries.
- `DELETE /api/v1/app/native/notifications/{pairing_id}/{event_id}` acknowledges local persistence and clears this device's pending ciphertext. Repeated, absent and other-device IDs return 204.

Missing/revoked credentials return `401 unauthorized`; invalid PUT JSON or a missing boolean returns `400 request_invalid`; database failures return `503 database_unavailable`. Pairing revocation clears pending ciphertext immediately. Code/activity expiration affects display, while pending messages remain fetchable for seven days after acceptance. Existing outbox retention and explicit delivery-history deletion cascade to these records. The existing native-delivery event key owns idempotency; there is no receipt table.

Core persists the quiet or omitted decision before ordinary submission. Retries reuse the saved envelope. A crash between activity acceptance and decision persistence resumes ordinary delivery and can duplicate an activity. Once omission is persisted, recovery uses the pending ciphertext even after the activity ends. Real-device APNs and passive-presentation acceptance remain required before release.
