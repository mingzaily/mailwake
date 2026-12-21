package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mingzaily/mailwake/internal/fault"
)

// respondFault maps stable business codes at the HTTP boundary. Raw internal
// errors use the database-unavailable fallback and never reach the response.
func respondFault(c *gin.Context, err error) {
	failure := fault.From(err, "database_unavailable")

	status := http.StatusBadRequest
	switch failure.Code {
	case "outlook_unavailable", "outlook_sign_in_interrupted":
		status = http.StatusBadGateway
	case "outlook_pending":
		status = http.StatusConflict
	case "discovery_busy":
		status = http.StatusTooManyRequests
		c.Header("Retry-After", "1")
	case "too_many_attempts", "rate_limited":
		status = http.StatusTooManyRequests
		c.Header("Retry-After", failure.Params["retry_after"])
	case "database_unavailable", "configuration_corrupt", "subscriptions_storage_failed":
		status = http.StatusServiceUnavailable
	case "message_not_found", "mailbox_not_found", "invitation_not_found", "controller_not_found", "native_pairing_not_found":
		status = http.StatusNotFound
	case "invitation_used", "invitation_expired":
		status = http.StatusGone
	case "content_permission_required", "forbidden":
		status = http.StatusForbidden
	case "message_timeout":
		status = http.StatusGatewayTimeout
	case "message_content_invalid":
		status = http.StatusUnprocessableEntity
	case "message_too_large", "sync_page_too_large":
		status = http.StatusRequestEntityTooLarge
	case "message_unavailable":
		status = http.StatusServiceUnavailable
		if seconds := failure.Params["retry_after"]; seconds != "" {
			c.Header("Retry-After", seconds)
		}
	case "native_push_unavailable":
		status = http.StatusServiceUnavailable
	case "mailbox_duplicate", "setup_complete", "settings_conflict", "subscriptions_conflict", "sync_cursor_invalid":
		status = http.StatusConflict
	case "unauthorized", "login_credentials_invalid":
		status = http.StatusUnauthorized
	case "setup_required", "csrf_invalid":
		status = http.StatusForbidden
	case "setup_code_invalid", "current_password_invalid", "configuration_invalid", "connection_budget_exceeded", "connection_limit_invalid", "mailbox_required", "delivery_test_failed",
		"native_target_required", "native_target_unavailable", "credential_required", "config_imap_address_invalid", "config_account_required", "config_language_invalid", "config_retry_count_invalid",
		"mailbox_password_required_for_change", "bark_key_required_for_change",
		"config_preview_invalid", "config_bark_endpoint_invalid", "config_webhook_url_invalid", "config_webhook_secret_invalid", "config_delivery_channel_invalid",
		"code_rules_limit_exceeded", "code_rule_keyword_invalid", "code_rule_sender_invalid", "code_rule_sender_duplicate", "code_rule_shape_invalid",
		"request_invalid", "scope_invalid", "core_origin_invalid":
		status = http.StatusBadRequest
	}
	respondError(c, status, failure)
}
