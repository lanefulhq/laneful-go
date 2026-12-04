package laneful

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// Workspace is a workspace of the organization.
type Workspace struct {
	WorkspaceID int64  `json:"workspace_id"`
	Name        string `json:"name"`
}

// Pagination holds the cursor of the next page of a listing.
type Pagination struct {
	// NextCursor fetches the next page. Nil when there are no more results.
	NextCursor *string `json:"next_cursor,omitempty"`
}

// ListWorkspacesParams holds the optional filters for ListWorkspaces.
type ListWorkspacesParams struct {
	// Cursor is the pagination cursor from a previous page.
	Cursor string
	// Limit is the maximum number of workspaces to return (default 50, max 1000).
	Limit int
	// FilterName filters workspaces by name (the filter[name] query parameter).
	FilterName string
}

// ListWorkspacesResponse is one page of workspaces.
type ListWorkspacesResponse struct {
	Workspaces []Workspace `json:"workspaces"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// CreateWorkspaceRequest is the request body for creating a workspace.
type CreateWorkspaceRequest struct {
	Name string `json:"name"`
}

// UpdateWorkspaceRequest is the request body for renaming a workspace.
type UpdateWorkspaceRequest struct {
	WorkspaceID int64  `json:"workspace_id"`
	Name        string `json:"name"`
}

// ListWorkspaces retrieves a paginated list of the organization's workspaces.
func (c *OrgClient) ListWorkspaces(ctx context.Context, params *ListWorkspacesParams) (*ListWorkspacesResponse, error) {
	q := url.Values{}
	if params != nil {
		setPage(q, params.Cursor, params.Limit)
		if params.FilterName != "" {
			q.Set("filter[name]", params.FilterName)
		}
	}
	return doJSON[ListWorkspacesResponse](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/workspaces", q), nil)
}

// CreateWorkspace creates a new workspace.
func (c *OrgClient) CreateWorkspace(ctx context.Context, request *CreateWorkspaceRequest) (*Workspace, error) {
	return doJSON[Workspace](ctx, &c.apiClient, http.MethodPost, c.baseURL+"/v1/workspaces", request)
}

// UpdateWorkspace renames a workspace.
func (c *OrgClient) UpdateWorkspace(ctx context.Context, request *UpdateWorkspaceRequest) (*SuccessResponse, error) {
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodPut, c.baseURL+"/v1/workspaces", request)
}

// DeleteWorkspace deletes a workspace. Its API keys, domains and webhooks are
// deleted immediately; its remaining data (bounces, unsubscribes, unsubscribe
// groups, templates, access logs and settings) is deleted 30 days later.
func (c *OrgClient) DeleteWorkspace(ctx context.Context, workspaceID int64) (*SuccessResponse, error) {
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodDelete, fmt.Sprintf("%s/v1/workspaces/%d", c.baseURL, workspaceID), nil)
}
