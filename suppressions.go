package laneful

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Bounce is a bounce or spam complaint recorded for an address.
type Bounce struct {
	Email string `json:"email"`
	// Code is the SMTP response code, or "spam-complaint" for a spam complaint.
	Code         string `json:"code"`
	ExtendedCode string `json:"extended_code"`
	Text         string `json:"text"`
	// IsHard marks a permanent failure. Only hard bounces suppress sends.
	IsHard bool `json:"is_hard"`
	// DeliverabilityIssue is true when the bounce was caused on the sending side
	// (reputation, authentication or content) rather than by the address.
	DeliverabilityIssue bool  `json:"deliverability_issue"`
	CreatedAt           int64 `json:"created_at"`
	ProfileID           int64 `json:"profile_id,omitempty"`
}

// ListBouncesParams holds the optional filters for ListBounces.
type ListBouncesParams struct {
	Cursor string
	// Limit is the maximum number of bounces to return (default 50, max 1000).
	Limit int
	// Email filters bounces by address.
	Email string
}

// ListBouncesResponse is one page of bounces.
type ListBouncesResponse struct {
	Bounces    []Bounce `json:"bounces"`
	NextCursor *string  `json:"next_cursor,omitempty"`
}

// Unsubscribe is an unsubscribed address and the groups it unsubscribed from.
type Unsubscribe struct {
	Email             string             `json:"email"`
	UnsubscribeGroups []UnsubscribeGroup `json:"unsubscribe_groups,omitempty"`
	CreatedAt         int64              `json:"created_at"`
}

// ListUnsubscribesParams holds the optional filters for ListUnsubscribes.
type ListUnsubscribesParams struct {
	Cursor string
	// Limit is the maximum number of unsubscribes to return (default 50, max 1000).
	Limit int
	// UnsubscribeGroupID filters to one unsubscribe group when not zero.
	UnsubscribeGroupID int64
}

// ListUnsubscribesResponse is one page of unsubscribes.
type ListUnsubscribesResponse struct {
	Unsubscribes []Unsubscribe `json:"unsubscribes"`
	NextCursor   *string       `json:"next_cursor,omitempty"`
}

type emailsRequest struct {
	Emails []string `json:"emails"`
}

// ListBounces retrieves a paginated list of a workspace's bounces.
func (c *OrgClient) ListBounces(ctx context.Context, workspaceID int64, params *ListBouncesParams) (*ListBouncesResponse, error) {
	q := url.Values{}
	if params != nil {
		setPage(q, params.Cursor, params.Limit)
		if params.Email != "" {
			q.Set("email", params.Email)
		}
	}
	endpoint := fmt.Sprintf("%s/v1/workspaces/%d/bounces", c.baseURL, workspaceID)
	return doJSON[ListBouncesResponse](ctx, &c.apiClient, http.MethodGet, withQuery(endpoint, q), nil)
}

// DeleteBounces removes addresses from a workspace's bounce list, so email is
// sent to them again.
func (c *OrgClient) DeleteBounces(ctx context.Context, workspaceID int64, emails []string) (*SuccessResponse, error) {
	endpoint := fmt.Sprintf("%s/v1/workspaces/%d/bounces", c.baseURL, workspaceID)
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodDelete, endpoint, &emailsRequest{Emails: emails})
}

// ListUnsubscribes retrieves a paginated list of a workspace's unsubscribes.
func (c *OrgClient) ListUnsubscribes(ctx context.Context, workspaceID int64, params *ListUnsubscribesParams) (*ListUnsubscribesResponse, error) {
	q := url.Values{}
	if params != nil {
		setPage(q, params.Cursor, params.Limit)
		if params.UnsubscribeGroupID != 0 {
			q.Set("unsubscribe_group_id", strconv.FormatInt(params.UnsubscribeGroupID, 10))
		}
	}
	endpoint := fmt.Sprintf("%s/v1/workspaces/%d/unsubscribes", c.baseURL, workspaceID)
	return doJSON[ListUnsubscribesResponse](ctx, &c.apiClient, http.MethodGet, withQuery(endpoint, q), nil)
}

// DeleteUnsubscribes removes addresses from a workspace's unsubscribe list.
func (c *OrgClient) DeleteUnsubscribes(ctx context.Context, workspaceID int64, emails []string) (*SuccessResponse, error) {
	endpoint := fmt.Sprintf("%s/v1/workspaces/%d/unsubscribes", c.baseURL, workspaceID)
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodDelete, endpoint, &emailsRequest{Emails: emails})
}
