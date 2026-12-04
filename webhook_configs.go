package laneful

import (
	"context"
	"fmt"
	"net/http"
)

// Webhook payload formats, for WebhookConfig.TransformationType.
const (
	TransformationLaneful  = "laneful"
	TransformationMailgun  = "mailgun"
	TransformationSendgrid = "sendgrid"
)

// WebhookConfig is a webhook endpoint of a workspace, managed with the
// Organization API. (VerifyWebhookSignature checks the deliveries it receives.)
type WebhookConfig struct {
	WebhookID   int64  `json:"webhook_id"`
	WorkspaceID int64  `json:"workspace_id"`
	WebhookURL  string `json:"webhook_url"`
	// EventTypes lists the subscribed event types; empty means all events.
	EventTypes         []string `json:"event_types"`
	BatchMode          bool     `json:"batch_mode"`
	TransformationType string   `json:"transformation_type"`
	CreatedAt          int64    `json:"created_at"`
}

// WebhookConfigRequest creates or replaces a webhook.
//
// WebhookURL must use https:// and be publicly reachable. EventTypes may hold
// "request", "delivery", "open", "click", "drop", "spam_complaint",
// "unsubscribe" and "bounce" (at most 100; empty subscribes to all events).
// UpdateWebhook replaces the whole configuration: an empty TransformationType
// resets to "laneful" and BatchMode false resets batching, so send the current
// values to keep them.
type WebhookConfigRequest struct {
	WebhookURL         string   `json:"webhook_url"`
	EventTypes         []string `json:"event_types"`
	BatchMode          bool     `json:"batch_mode"`
	TransformationType string   `json:"transformation_type,omitempty"`
}

// CreateWebhookResponse holds the new webhook and its signing secret. Other
// webhook responses don't include the secret; GetWebhookSecret reads it again.
type CreateWebhookResponse struct {
	Webhook       *WebhookConfig `json:"webhook"`
	SigningSecret string         `json:"signing_secret"`
}

// WebhookConfigResponse wraps a single webhook.
type WebhookConfigResponse struct {
	Webhook *WebhookConfig `json:"webhook"`
}

// ListWebhooksResponse lists a workspace's webhooks.
type ListWebhooksResponse struct {
	Webhooks []WebhookConfig `json:"webhooks"`
}

// WebhookSecretResponse holds a webhook's signing secret.
type WebhookSecretResponse struct {
	SigningSecret string `json:"signing_secret"`
}

func (c *OrgClient) webhooksURL(workspaceID int64) string {
	return fmt.Sprintf("%s/v1/workspaces/%d/webhooks", c.baseURL, workspaceID)
}

// ListWebhooks lists the webhooks of a workspace.
func (c *OrgClient) ListWebhooks(ctx context.Context, workspaceID int64) (*ListWebhooksResponse, error) {
	return doJSON[ListWebhooksResponse](ctx, &c.apiClient, http.MethodGet, c.webhooksURL(workspaceID), nil)
}

// CreateWebhook creates a webhook (at most 5 per workspace; a sixth returns 429)
// and returns its signing secret.
func (c *OrgClient) CreateWebhook(ctx context.Context, workspaceID int64, request *WebhookConfigRequest) (*CreateWebhookResponse, error) {
	return doJSON[CreateWebhookResponse](ctx, &c.apiClient, http.MethodPost, c.webhooksURL(workspaceID), request)
}

// GetWebhook retrieves a webhook.
func (c *OrgClient) GetWebhook(ctx context.Context, workspaceID, webhookID int64) (*WebhookConfigResponse, error) {
	return doJSON[WebhookConfigResponse](ctx, &c.apiClient, http.MethodGet, fmt.Sprintf("%s/%d", c.webhooksURL(workspaceID), webhookID), nil)
}

// UpdateWebhook replaces a webhook's configuration; see WebhookConfigRequest.
func (c *OrgClient) UpdateWebhook(ctx context.Context, workspaceID, webhookID int64, request *WebhookConfigRequest) (*WebhookConfigResponse, error) {
	return doJSON[WebhookConfigResponse](ctx, &c.apiClient, http.MethodPatch, fmt.Sprintf("%s/%d", c.webhooksURL(workspaceID), webhookID), request)
}

// DeleteWebhook deletes a webhook.
func (c *OrgClient) DeleteWebhook(ctx context.Context, workspaceID, webhookID int64) (*SuccessResponse, error) {
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodDelete, fmt.Sprintf("%s/%d", c.webhooksURL(workspaceID), webhookID), nil)
}

// GetWebhookSecret reads a webhook's signing secret, used with
// VerifyWebhookSignature. Read Only organization keys can't call it.
func (c *OrgClient) GetWebhookSecret(ctx context.Context, workspaceID, webhookID int64) (*WebhookSecretResponse, error) {
	return doJSON[WebhookSecretResponse](ctx, &c.apiClient, http.MethodGet, fmt.Sprintf("%s/%d/secret", c.webhooksURL(workspaceID), webhookID), nil)
}
