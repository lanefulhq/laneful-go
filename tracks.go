package laneful

import (
	"context"
	"net/http"
	"net/url"
)

// Track is a group of lanes that email is sent through.
type Track struct {
	TrackID string `json:"track_id"`
	Title   string `json:"title"`
	// Type is the track type; currently always "email".
	Type string   `json:"type"`
	Tags []string `json:"tags,omitempty"`
	// HourlyLimit is the most emails the track's IP lanes may send per hour.
	HourlyLimit int64 `json:"hourly_limit,omitempty"`
	CreatedAt   int64 `json:"created_at"`
}

// TrackResponse wraps a single track.
type TrackResponse struct {
	Track *Track `json:"track"`
}

// CreateTrackRequest is the request body for creating a track.
type CreateTrackRequest struct {
	Title string `json:"title"`
	// Type defaults to "email".
	Type    string   `json:"type,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	LaneIDs []string `json:"lane_ids,omitempty"`
}

// UpdateTrackRequest changes a track; fields left empty are unchanged.
type UpdateTrackRequest struct {
	Title         string   `json:"title,omitempty"`
	AddLaneIDs    []string `json:"add_lane_ids,omitempty"`
	RemoveLaneIDs []string `json:"remove_lane_ids,omitempty"`
	// Tags replaces the track's tags when not nil; an empty slice clears them.
	Tags *[]string `json:"tags,omitempty"`
}

// ListTracksParams holds the optional pagination for ListTracks.
type ListTracksParams struct {
	Cursor string
	// Limit is the maximum number of tracks to return (default 50, max 100).
	Limit int
}

// ListTracksResponse is one page of tracks.
type ListTracksResponse struct {
	Tracks     []Track     `json:"tracks"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// ListTracks retrieves a paginated list of the organization's tracks.
func (c *OrgClient) ListTracks(ctx context.Context, params *ListTracksParams) (*ListTracksResponse, error) {
	q := url.Values{}
	if params != nil {
		setPage(q, params.Cursor, params.Limit)
	}
	return doJSON[ListTracksResponse](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/tracks", q), nil)
}

// CreateTrack creates a track, optionally with lanes.
func (c *OrgClient) CreateTrack(ctx context.Context, request *CreateTrackRequest) (*TrackResponse, error) {
	return doJSON[TrackResponse](ctx, &c.apiClient, http.MethodPost, c.baseURL+"/v1/tracks", request)
}

// GetTrack retrieves a track.
func (c *OrgClient) GetTrack(ctx context.Context, trackID string) (*TrackResponse, error) {
	return doJSON[TrackResponse](ctx, &c.apiClient, http.MethodGet, c.baseURL+"/v1/tracks/"+url.PathEscape(trackID), nil)
}

// UpdateTrack renames a track, adds or removes lanes, or replaces its tags.
func (c *OrgClient) UpdateTrack(ctx context.Context, trackID string, request *UpdateTrackRequest) (*TrackResponse, error) {
	return doJSON[TrackResponse](ctx, &c.apiClient, http.MethodPatch, c.baseURL+"/v1/tracks/"+url.PathEscape(trackID), request)
}

// DeleteTrack deletes a track. It fails with 400 while the track is in use.
func (c *OrgClient) DeleteTrack(ctx context.Context, trackID string) (*SuccessResponse, error) {
	return doJSON[SuccessResponse](ctx, &c.apiClient, http.MethodDelete, c.baseURL+"/v1/tracks/"+url.PathEscape(trackID), nil)
}

// ListTrackLanes retrieves a paginated list of a track's lanes.
func (c *OrgClient) ListTrackLanes(ctx context.Context, trackID string, params *ListLanesParams) (*ListLanesResponse, error) {
	q := url.Values{}
	if params != nil {
		setPage(q, params.Cursor, params.Limit)
	}
	return doJSON[ListLanesResponse](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/tracks/"+url.PathEscape(trackID)+"/lanes", q), nil)
}
