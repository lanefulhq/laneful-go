package laneful

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// APIKey is a workspace API key, used to send email for that workspace.
type APIKey struct {
	APIKeyID    string `json:"api_key_id"`
	WorkspaceID int64  `json:"workspace_id"`
	Name        string `json:"name"`
	// TrackID is the track email sent with the key goes through. A domain's
	// EmailTrackID overrides it for email from that domain.
	TrackID string `json:"track_id"`
	// AllowedIPs lists the IPv4 addresses or CIDR ranges allowed to use the key;
	// empty means any IP.
	AllowedIPs []string `json:"allowed_ips,omitempty"`
	CreatedAt  int64    `json:"created_at"`
	// Key is the secret key, returned only by CreateAPIKey.
	Key string `json:"key,omitempty"`
}

// APIKeyResponse wraps a single API key.
type APIKeyResponse struct {
	APIKey *APIKey `json:"api_key"`
}

// ListAPIKeysResponse lists a workspace's API keys.
type ListAPIKeysResponse struct {
	APIKeys []APIKey `json:"api_keys"`
}

// CreateAPIKeyRequest is the request body for creating an API key.
type CreateAPIKeyRequest struct {
	Name       string   `json:"name"`
	TrackID    string   `json:"track_id"`
	AllowedIPs []string `json:"allowed_ips,omitempty"`
}

// UpdateAPIKeyRequest changes an API key; fields left empty or nil are unchanged.
type UpdateAPIKeyRequest struct {
	Name    string `json:"name,omitempty"`
	TrackID string `json:"track_id,omitempty"`
	// AllowedIPs replaces the allowed IPs when not nil; an empty slice allows any IP.
	AllowedIPs *[]string `json:"allowed_ips,omitempty"`
}

func (c *OrgClient) apiKeysURL(workspaceID int64) string {
	return fmt.Sprintf("%s/v1/workspaces/%d/api_keys", c.baseURL, workspaceID)
}

// ListAPIKeys lists the API keys of a workspace.
func (c *OrgClient) ListAPIKeys(ctx context.Context, workspaceID int64) (*ListAPIKeysResponse, error) {
	return doJSON[ListAPIKeysResponse](ctx, &c.apiClient, http.MethodGet, c.apiKeysURL(workspaceID), nil)
}

// CreateAPIKey creates an API key. The response's APIKey.Key is the only time
// the secret is returned.
func (c *OrgClient) CreateAPIKey(ctx context.Context, workspaceID int64, request *CreateAPIKeyRequest) (*APIKeyResponse, error) {
	return doJSON[APIKeyResponse](ctx, &c.apiClient, http.MethodPost, c.apiKeysURL(workspaceID), request)
}

// GetAPIKey retrieves an API key (without its secret).
func (c *OrgClient) GetAPIKey(ctx context.Context, workspaceID int64, apiKeyID string) (*APIKeyResponse, error) {
	return doJSON[APIKeyResponse](ctx, &c.apiClient, http.MethodGet, c.apiKeysURL(workspaceID)+"/"+url.PathEscape(apiKeyID), nil)
}

// UpdateAPIKey changes an API key's name, track or allowed IPs.
func (c *OrgClient) UpdateAPIKey(ctx context.Context, workspaceID int64, apiKeyID string, request *UpdateAPIKeyRequest) (*APIKeyResponse, error) {
	return doJSON[APIKeyResponse](ctx, &c.apiClient, http.MethodPatch, c.apiKeysURL(workspaceID)+"/"+url.PathEscape(apiKeyID), request)
}

// DeleteAPIKey deletes an API key.
func (c *OrgClient) DeleteAPIKey(ctx context.Context, workspaceID int64, apiKeyID string) (*SuccessResponse, error) {
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodDelete, c.apiKeysURL(workspaceID)+"/"+url.PathEscape(apiKeyID), nil)
}
