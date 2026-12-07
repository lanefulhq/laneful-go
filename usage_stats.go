package laneful

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// Granularity is the bucket size of usage and stats entries.
type Granularity string

const (
	GranularityDay   Granularity = "day"
	GranularityMonth Granularity = "month"
)

// TimeSeriesParams holds the optional filters for GetEmailUsage and
// GetEmailStats. The zero value counts all workspaces from the first day of the
// current UTC month through today, per day. The range can span at most 90 days
// per day and 365 days per month.
type TimeSeriesParams struct {
	// WorkspaceIDs limits the count to these workspaces (at most 100). Empty
	// means all workspaces of the organization.
	WorkspaceIDs []int64
	// StartDate is the first UTC day counted (inclusive).
	StartDate time.Time
	// EndDate is the last UTC day counted (inclusive).
	EndDate time.Time
	// Granularity is the bucket size; empty means day.
	Granularity Granularity
}

func (p *TimeSeriesParams) query() url.Values {
	q := url.Values{}
	if p != nil {
		setWorkspaceIDs(q, p.WorkspaceIDs)
		setDates(q, p.StartDate, p.EndDate)
		if p.Granularity != "" {
			q.Set("granularity", string(p.Granularity))
		}
	}
	return q
}

// EmailUsageEntry counts the emails sent in one bucket. StartDate and EndDate
// are the same day per day, and the first and last day of the month (clipped
// to the requested range) per month.
type EmailUsageEntry struct {
	StartDate Date  `json:"start_date"`
	EndDate   Date  `json:"end_date"`
	Sent      int64 `json:"sent"`
}

// EmailUsageTotal counts the emails sent over the whole range.
type EmailUsageTotal struct {
	Sent int64 `json:"sent"`
}

// EmailUsage is the organization's email usage over a range. Usage has one
// entry per day or month of the range, oldest first, including empty ones.
type EmailUsage struct {
	StartDate   Date              `json:"start_date"`
	EndDate     Date              `json:"end_date"`
	Granularity Granularity       `json:"granularity"`
	Total       EmailUsageTotal   `json:"total"`
	Usage       []EmailUsageEntry `json:"usage"`
}

// EmailStatsCounts counts email events. Events are counted on the UTC day they
// happened, so Delivered can exceed Sent for a bucket.
type EmailStatsCounts struct {
	Sent           int64 `json:"sent"`
	Delivered      int64 `json:"delivered"`
	HardBounces    int64 `json:"hard_bounces"`
	SoftBounces    int64 `json:"soft_bounces"`
	Drops          int64 `json:"drops"`
	SpamComplaints int64 `json:"spam_complaints"`
	Unsubscribes   int64 `json:"unsubscribes"`
	Opens          int64 `json:"opens"`
	Clicks         int64 `json:"clicks"`
}

// EmailStatsEntry counts the events of one bucket.
type EmailStatsEntry struct {
	StartDate Date `json:"start_date"`
	EndDate   Date `json:"end_date"`
	EmailStatsCounts
}

// EmailStats is what happened to the organization's email over a range. Stats
// has one entry per day or month of the range, oldest first, including empty ones.
type EmailStats struct {
	StartDate   Date              `json:"start_date"`
	EndDate     Date              `json:"end_date"`
	Granularity Granularity       `json:"granularity"`
	Total       EmailStatsCounts  `json:"total"`
	Stats       []EmailStatsEntry `json:"stats"`
}

// GetEmailUsage retrieves how many emails the organization sent, per UTC day or
// month. An email counts as sent when Laneful accepts the send request.
func (c *OrgClient) GetEmailUsage(ctx context.Context, params *TimeSeriesParams) (*EmailUsage, error) {
	return doJSON[EmailUsage](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/usage/emails", params.query()), nil)
}

// GetEmailStats retrieves deliveries, bounces, drops, spam complaints,
// unsubscribes, opens and clicks of the organization's email, per UTC day or month.
func (c *OrgClient) GetEmailStats(ctx context.Context, params *TimeSeriesParams) (*EmailStats, error) {
	return doJSON[EmailStats](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/stats/emails", params.query()), nil)
}
