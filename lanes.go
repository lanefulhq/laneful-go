package laneful

import (
	"context"
	"net/http"
	"net/url"
)

// Lane types, for ListLanesParams.Type.
const (
	LaneTypeIP    = "ip"
	LaneTypeRelay = "relay"
)

// Lane is a sending path: a dedicated IP (IPLane) or an SMTP relay (RelayLane).
type Lane struct {
	LaneID         string     `json:"lane_id"`
	OrganizationID int64      `json:"organization_id"`
	CreatedAt      int64      `json:"created_at"`
	Title          string     `json:"title"`
	IPLane         *IPLane    `json:"ip_lane,omitempty"`
	RelayLane      *RelayLane `json:"relay_lane,omitempty"`
}

// IPLane is the IP of an IP lane, assigned by Laneful.
type IPLane struct {
	IP string `json:"ip,omitempty"`
}

// RelayLane is the SMTP relay of a relay lane. The password is never returned.
type RelayLane struct {
	Hostname string `json:"hostname"`
	Username string `json:"username"`
	Port     int    `json:"port"`
	UseTLS   bool   `json:"use_tls"`
}

// CreateRelayLane holds the SMTP credentials of a new relay lane.
type CreateRelayLane struct {
	Hostname string `json:"hostname"`
	Username string `json:"username"`
	Password string `json:"password"`
	Port     int    `json:"port"`
	// UseTLS: true for TLS from the start of the connection (implicit TLS,
	// usually port 465); false (the default) for a plain connection upgraded
	// with STARTTLS when the server offers it (usually port 587).
	UseTLS bool `json:"use_tls,omitempty"`
}

// CreateLaneRequest creates an IP lane (set IPLane to &IPLane{}; the IP is
// assigned automatically) or a relay lane (set RelayLane). Set exactly one.
type CreateLaneRequest struct {
	Title     string           `json:"title"`
	IPLane    *IPLane          `json:"ip_lane,omitempty"`
	RelayLane *CreateRelayLane `json:"relay_lane,omitempty"`
}

// CreateLaneResponse holds the ID of the new lane.
type CreateLaneResponse struct {
	LaneID string `json:"lane_id"`
}

// ListLanesParams holds the optional filters for ListLanes and ListTrackLanes.
type ListLanesParams struct {
	// Type filters by lane type (LaneTypeIP or LaneTypeRelay). Ignored by ListTrackLanes.
	Type string
	// Cursor is the pagination cursor from a previous page.
	Cursor string
	// Limit is the maximum number of lanes to return (max 100).
	Limit int
}

// ListLanesResponse is one page of lanes.
type ListLanesResponse struct {
	Lanes      []Lane      `json:"lanes"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// ListLanes retrieves a paginated list of the organization's lanes.
func (c *OrgClient) ListLanes(ctx context.Context, params *ListLanesParams) (*ListLanesResponse, error) {
	q := url.Values{}
	if params != nil {
		setPage(q, params.Cursor, params.Limit)
		if params.Type != "" {
			q.Set("type", params.Type)
		}
	}
	return doJSON[ListLanesResponse](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/lanes", q), nil)
}

// CreateLane creates an IP or relay lane.
func (c *OrgClient) CreateLane(ctx context.Context, request *CreateLaneRequest) (*CreateLaneResponse, error) {
	return doJSON[CreateLaneResponse](ctx, &c.apiClient, http.MethodPost, c.baseURL+"/v1/lanes", request)
}

// GetLane retrieves a lane.
func (c *OrgClient) GetLane(ctx context.Context, laneID string) (*Lane, error) {
	return doJSON[Lane](ctx, &c.apiClient, http.MethodGet, c.baseURL+"/v1/lanes/"+url.PathEscape(laneID), nil)
}

// DeleteLane deletes a lane. It fails with 400 while the lane is in use.
func (c *OrgClient) DeleteLane(ctx context.Context, laneID string) (*SuccessResponse, error) {
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodDelete, c.baseURL+"/v1/lanes/"+url.PathEscape(laneID), nil)
}
