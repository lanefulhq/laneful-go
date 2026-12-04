package laneful

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// dateLayout is the wire format for calendar dates used by the analytics API.
const dateLayout = "2006-01-02"

// Date is a calendar date (no time component) serialized as YYYY-MM-DD.
// It embeds time.Time, so all the usual time.Time accessors are available;
// use the embedded Time field when you need the underlying value.
type Date struct {
	time.Time
}

// MarshalJSON renders the date as a YYYY-MM-DD string.
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format(dateLayout))
}

// UnmarshalJSON parses a YYYY-MM-DD string. An empty string yields the zero date.
func (d *Date) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		d.Time = time.Time{}
		return nil
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return fmt.Errorf("invalid date %q: %w", s, err)
	}
	d.Time = t
	return nil
}

// String returns the YYYY-MM-DD representation of the date.
func (d Date) String() string {
	return d.Format(dateLayout)
}

// SndsFilterResult is the Microsoft SNDS spam-filter verdict for a day.
type SndsFilterResult string

const (
	// SndsFilterUnknown indicates the verdict was not available for the day.
	SndsFilterUnknown SndsFilterResult = ""
	SndsFilterGreen   SndsFilterResult = "GREEN"
	SndsFilterYellow  SndsFilterResult = "YELLOW"
	SndsFilterRed     SndsFilterResult = "RED"
)

// DomainSpamRatioRadar reports a sending domain whose spam complaint ratio
// reached a critical level (0.1% or more of delivered messages) at a specific
// mailbox provider on a specific day.
type DomainSpamRatioRadar struct {
	// WorkspaceID is the workspace the domain belongs to.
	WorkspaceID int64 `json:"workspace_id"`
	// Domain is the sending domain the radar entry refers to.
	Domain string `json:"domain"`
	// Esp is the mailbox provider the spam complaints were reported by
	// (e.g. "Gmail", "Outlook", "Yahoo"), "UnsetProvider" when unknown.
	Esp string `json:"esp"`
	// SpamRatio is spam complaints as a percentage of delivered messages for
	// the day (0.265 = 0.265%). Only values of at least 0.1 (0.1%) are reported.
	SpamRatio float64 `json:"spam_ratio"`
	// Date is the UTC day the radar entry refers to.
	Date Date `json:"date"`
}

// GooglePostmasterSpamReport is a daily spam-rate report for a domain from
// Google Postmaster Tools.
type GooglePostmasterSpamReport struct {
	// WorkspaceID is the workspace the domain belongs to.
	WorkspaceID int64 `json:"workspace_id"`
	// Domain is the sending domain the report is for.
	Domain string `json:"domain"`
	// Date is the UTC day of the report.
	Date Date `json:"date"`
	// SpamRatio is the percentage of delivered mail that Gmail users marked as
	// spam (0.05 = 0.05%). Google recommends keeping this below 0.1%.
	SpamRatio float64 `json:"spam_ratio"`
}

// SndsReport is a daily report for a sending IP from Microsoft SNDS (Smart
// Network Data Services), covering Outlook.com traffic volume, spam filter
// verdict, complaint rate and spam trap hits.
type SndsReport struct {
	// IP is the sending IP address the report is for.
	IP string `json:"ip"`
	// Date is the UTC day of the report.
	Date Date `json:"date"`
	// RcptCommands is the number of RCPT commands seen from the IP.
	RcptCommands int64 `json:"rcpt_commands"`
	// DataCommands is the number of DATA commands seen from the IP.
	DataCommands int64 `json:"data_commands"`
	// MessageRecipients is the number of message recipients.
	MessageRecipients int64 `json:"message_recipients"`
	// FilterResult is the spam filter verdict for the day.
	FilterResult SndsFilterResult `json:"filter_result"`
	// ComplaintRate is the percentage of recipients that reported the mail as
	// junk (0.1 = 0.1%).
	ComplaintRate float64 `json:"complaint_rate"`
	// TrapHits is the number of messages sent to spam trap addresses.
	TrapHits int64 `json:"trap_hits"`
}

// ListDomainSpamRatioRadarParams holds the optional filters for
// ListDomainSpamRatioRadar. The zero value requests the default range (the
// current UTC day and the 7 days before it) across all workspaces.
type ListDomainSpamRatioRadarParams struct {
	// WorkspaceIDs filters results to specific workspaces. Empty means all
	// workspaces of the organization.
	WorkspaceIDs []int64
	// Domain filters results to a specific sending domain.
	Domain string
	// StartDate is the inclusive start of the range (UTC). Zero means 7 days ago.
	StartDate time.Time
	// EndDate is the inclusive end of the range (UTC). Zero means today.
	EndDate time.Time
	// Cursor is the pagination cursor from a previous page.
	Cursor string
	// Limit is the maximum number of results to return (default 50, max 200).
	Limit int
}

// ListDomainSpamRatioRadarResponse is one page of domain spam ratio radar entries.
type ListDomainSpamRatioRadarResponse struct {
	// Radar lists domains with concerning spam ratios, ordered by date (newest first).
	Radar []DomainSpamRatioRadar `json:"radar"`
	// NextCursor fetches the next page. Nil when there are no more results.
	NextCursor *string `json:"next_cursor,omitempty"`
}

// ListDomainSpamRatioRadar retrieves domains of the organization whose spam
// complaint ratio reached a critical level (0.1% or more of delivered messages)
// at a mailbox provider on a day within the requested range.
func (c *OrgClient) ListDomainSpamRatioRadar(ctx context.Context, params *ListDomainSpamRatioRadarParams) (*ListDomainSpamRatioRadarResponse, error) {
	endpoint := c.baseURL + "/v1/analytics/radar/domain-spam-ratio"
	if params != nil {
		q := url.Values{}
		for _, id := range params.WorkspaceIDs {
			q.Add("workspace_ids", strconv.FormatInt(id, 10))
		}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if !params.StartDate.IsZero() {
			q.Set("start_date", params.StartDate.Format(dateLayout))
		}
		if !params.EndDate.IsZero() {
			q.Set("end_date", params.EndDate.Format(dateLayout))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if encoded := q.Encode(); encoded != "" {
			endpoint += "?" + encoded
		}
	}

	var result ListDomainSpamRatioRadarResponse
	if err := c.doJSONRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListGooglePostmasterSpamReportsParams holds the optional filters for
// ListGooglePostmasterSpamReports. The zero value returns reports for all
// domains across all workspaces of the organization.
type ListGooglePostmasterSpamReportsParams struct {
	// WorkspaceIDs filters results to domains in specific workspaces. Empty
	// means all workspaces of the organization.
	WorkspaceIDs []int64
	// Domain filters results to a specific sending domain.
	Domain string
	// StartDate returns reports on or after this date (UTC, inclusive).
	StartDate time.Time
	// EndDate returns reports on or before this date (UTC, inclusive).
	EndDate time.Time
	// Cursor is the pagination cursor from a previous page.
	Cursor string
	// Limit is the maximum number of reports to return (default 50, max 200).
	Limit int
}

// ListGooglePostmasterSpamReportsResponse is one page of Google Postmaster spam reports.
type ListGooglePostmasterSpamReportsResponse struct {
	// SpamReports lists daily spam-rate reports ordered by domain and date.
	SpamReports []GooglePostmasterSpamReport `json:"spam_reports"`
	// NextCursor fetches the next page. Nil when there are no more results.
	NextCursor *string `json:"next_cursor,omitempty"`
}

// ListGooglePostmasterSpamReports retrieves daily Google Postmaster Tools
// spam-rate reports for the domains in the organization.
func (c *OrgClient) ListGooglePostmasterSpamReports(ctx context.Context, params *ListGooglePostmasterSpamReportsParams) (*ListGooglePostmasterSpamReportsResponse, error) {
	endpoint := c.baseURL + "/v1/analytics/google-postmaster/spam-reports"
	if params != nil {
		q := url.Values{}
		for _, id := range params.WorkspaceIDs {
			q.Add("workspace_ids", strconv.FormatInt(id, 10))
		}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if !params.StartDate.IsZero() {
			q.Set("start_date", params.StartDate.Format(dateLayout))
		}
		if !params.EndDate.IsZero() {
			q.Set("end_date", params.EndDate.Format(dateLayout))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if encoded := q.Encode(); encoded != "" {
			endpoint += "?" + encoded
		}
	}

	var result ListGooglePostmasterSpamReportsResponse
	if err := c.doJSONRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListSndsReportsParams holds the optional filters for ListSndsReports. The
// zero value returns reports for all sending IPs used by the organization's lanes.
type ListSndsReportsParams struct {
	// IP filters results to a specific sending IP address.
	IP string
	// StartDate returns reports on or after this date (UTC, inclusive).
	StartDate time.Time
	// EndDate returns reports on or before this date (UTC, inclusive).
	EndDate time.Time
	// Cursor is the pagination cursor from a previous page.
	Cursor string
	// Limit is the maximum number of reports to return (default 50, max 200).
	Limit int
}

// ListSndsReportsResponse is one page of Microsoft SNDS reports.
type ListSndsReportsResponse struct {
	// SndsReports lists daily SNDS reports ordered by IP and date.
	SndsReports []SndsReport `json:"snds_reports"`
	// NextCursor fetches the next page. Nil when there are no more results.
	NextCursor *string `json:"next_cursor,omitempty"`
}

// ListSndsReports retrieves daily Microsoft SNDS (Smart Network Data Services)
// reports for the sending IPs used by the organization's lanes.
func (c *OrgClient) ListSndsReports(ctx context.Context, params *ListSndsReportsParams) (*ListSndsReportsResponse, error) {
	endpoint := c.baseURL + "/v1/analytics/microsoft-snds/reports"
	if params != nil {
		q := url.Values{}
		if params.IP != "" {
			q.Set("ip", params.IP)
		}
		if !params.StartDate.IsZero() {
			q.Set("start_date", params.StartDate.Format(dateLayout))
		}
		if !params.EndDate.IsZero() {
			q.Set("end_date", params.EndDate.Format(dateLayout))
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if encoded := q.Encode(); encoded != "" {
			endpoint += "?" + encoded
		}
	}

	var result ListSndsReportsResponse
	if err := c.doJSONRequest(ctx, http.MethodGet, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// HealthBand is a deliverability health band of the domain fleet radar.
type HealthBand string

const (
	HealthCritical HealthBand = "critical"
	HealthWatch    HealthBand = "watch"
	HealthHealthy  HealthBand = "healthy"
	HealthNoData   HealthBand = "nodata"
)

// DomainFleetReason is one piece of evidence behind a domain's health bands.
type DomainFleetReason struct {
	// Source is the signal: "outlook_snds", "postmaster_spam", "event_spam",
	// "soft_bounce_warning", "bounce_critical", "hard_bounce", "dmarc_auth" or
	// "dmarc_policy".
	Source string `json:"source"`
	// Band is the band this evidence on its own argues for.
	Band HealthBand `json:"band"`
	// Day is the UTC day the evidence was observed.
	Day Date `json:"day"`
	// Value is the key value the evidence is about (an IP, a percentage, ...).
	Value string `json:"value"`
	// Detail explains more; empty when there is nothing more to say.
	Detail string `json:"detail"`
	// Metric is the changing figure behind the evidence, when one applies.
	Metric string `json:"metric,omitempty"`
}

// DomainFleetEntry is the deliverability health of one sending domain over the
// radar's window.
type DomainFleetEntry struct {
	Domain string `json:"domain"`
	// WorkspaceID is nil when the domain could not be resolved to a workspace.
	WorkspaceID *int64 `json:"workspace_id"`
	// Volume is the messages sent from the domain over the whole window.
	Volume int64 `json:"volume"`
	// Health is the worst band the domain reached on any day of the window.
	Health HealthBand `json:"health"`
	// DailyBands has one band per day of the window, oldest first.
	DailyBands []HealthBand `json:"daily_bands"`
	// Reasons are ordered worst band first, then most recent day first.
	Reasons []DomainFleetReason `json:"reasons"`
	// LowVolume is true when the domain sent fewer than 100 messages per day;
	// the bands then rest on thin data.
	LowVolume bool `json:"low_volume"`
	// FirstInBandAt is the earliest day the domain was already in its current
	// band; nil when Health is healthy or nodata.
	FirstInBandAt *Date `json:"first_in_band_at"`
	// ComputedAt is when the radar was computed.
	ComputedAt time.Time `json:"computed_at"`
}

// ListDomainFleetRadarParams holds the optional filters for ListDomainFleetRadar.
type ListDomainFleetRadarParams struct {
	// Days is the window length in UTC days ending today (default 3, max 7).
	Days int
	// Cursor is the pagination cursor from a previous page.
	Cursor string
	// Limit is the maximum number of results to return (default 50, max 200).
	Limit int
}

// ListDomainFleetRadarResponse is one page of the domain fleet radar.
type ListDomainFleetRadarResponse struct {
	// Domains are ordered worst band first, then highest volume first.
	Domains    []DomainFleetEntry `json:"domains"`
	NextCursor *string            `json:"next_cursor,omitempty"`
}

// ListDomainFleetRadar retrieves the deliverability health of every sending
// domain of the organization over the last Days UTC days, with the evidence
// (SNDS, Postmaster, delivery events, DMARC reports) behind each assessment.
func (c *OrgClient) ListDomainFleetRadar(ctx context.Context, params *ListDomainFleetRadarParams) (*ListDomainFleetRadarResponse, error) {
	q := url.Values{}
	if params != nil {
		setPage(q, params.Cursor, params.Limit)
		if params.Days > 0 {
			q.Set("days", strconv.Itoa(params.Days))
		}
	}
	return doJSON[ListDomainFleetRadarResponse](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/analytics/radar/domain-fleet", q), nil)
}

// TrackQueueDepth is the mail of one track currently queued for delivery.
type TrackQueueDepth struct {
	// Total is the sum of the ISP counts.
	Total int64 `json:"total"`
	// ISP counts queued mail by recipient mailbox provider ("Gmail", "Outlook",
	// ..., "Other" when not recognized). Only providers with queued mail appear.
	ISP map[string]int64 `json:"isp"`
}

// QueueDepth is the organization's mail currently queued for delivery.
type QueueDepth struct {
	// Enabled is false when queue depth isn't enabled for the organization
	// (enterprise contracts only); Tracks is then empty.
	Enabled bool `json:"enabled"`
	// Complete is false when some queued mail could not be counted; the counts
	// are then a lower bound.
	Complete bool `json:"complete"`
	// Tracks is keyed by track ID. Only tracks with queued mail appear.
	Tracks map[string]TrackQueueDepth `json:"tracks"`
}

// GetQueueDepth retrieves how much of the organization's mail is queued, per
// track and mailbox provider. Pass a trackID to read one track, or "" for all.
// Counts may be a few seconds old.
func (c *OrgClient) GetQueueDepth(ctx context.Context, trackID string) (*QueueDepth, error) {
	q := url.Values{}
	if trackID != "" {
		q.Set("track_id", trackID)
	}
	return doJSON[QueueDepth](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/analytics/queue-depth", q), nil)
}

// GooglePostmasterParams holds the optional filters for the Google Postmaster
// domain stats and compliance reports.
type GooglePostmasterParams struct {
	// WorkspaceIDs filters results to domains in specific workspaces.
	WorkspaceIDs []int64
	// Domain filters results to a specific sending domain.
	Domain string
	// StartDate is the inclusive start of the range (UTC).
	StartDate time.Time
	// EndDate is the inclusive end of the range (UTC).
	EndDate time.Time
	// Cursor is the pagination cursor from a previous page.
	Cursor string
	// Limit is the maximum number of results to return (default 50, max 200).
	Limit int
	// LatestOnly returns only each domain's reports on its latest date, its
	// current state (compliance reports only).
	LatestOnly bool
}

func (p *GooglePostmasterParams) query() url.Values {
	q := url.Values{}
	if p != nil {
		setWorkspaceIDs(q, p.WorkspaceIDs)
		if p.Domain != "" {
			q.Set("domain", p.Domain)
		}
		setDates(q, p.StartDate, p.EndDate)
		setPage(q, p.Cursor, p.Limit)
	}
	return q
}

// GooglePostmasterDomainStats is a daily Google Postmaster Tools report for a
// domain. Rates are percentages (0.05 = 0.05%).
type GooglePostmasterDomainStats struct {
	WorkspaceID                   int64   `json:"workspace_id"`
	Domain                        string  `json:"domain"`
	Date                          Date    `json:"date"`
	SpamRate                      float64 `json:"spam_rate"`
	DeliveryErrorRate             float64 `json:"delivery_error_rate"`
	RejectLowIPReputationRate     float64 `json:"reject_low_ip_reputation_rate"`
	RejectLowDomainReputationRate float64 `json:"reject_low_domain_reputation_rate"`
	RejectIPInRBLsRate            float64 `json:"reject_ip_in_rbls_rate"`
	RejectSpammyContentRate       float64 `json:"reject_spammy_content_rate"`
	RejectBadPTRRecordRate        float64 `json:"reject_bad_ptr_record_rate"`
	RejectBadAttachmentRate       float64 `json:"reject_bad_attachment_rate"`
	RejectStampPolicyRate         float64 `json:"reject_stamp_policy_rate"`
	RejectOtherRate               float64 `json:"reject_other_rate"`
	TempFailAnomalousTrafficRate  float64 `json:"temp_fail_anomalous_traffic_rate"`
	TempFailOtherRate             float64 `json:"temp_fail_other_rate"`
	SPFSuccessRate                float64 `json:"spf_success_rate"`
	DKIMSuccessRate               float64 `json:"dkim_success_rate"`
	DMARCSuccessRate              float64 `json:"dmarc_success_rate"`
	TLSOutboundRate               float64 `json:"tls_outbound_rate"`
}

// ListGooglePostmasterDomainStatsResponse is one page of domain stats.
type ListGooglePostmasterDomainStatsResponse struct {
	DomainStats []GooglePostmasterDomainStats `json:"domain_stats"`
	NextCursor  *string                       `json:"next_cursor,omitempty"`
}

// ListGooglePostmasterDomainStats retrieves daily Google Postmaster Tools stats
// (spam, rejection, authentication and TLS rates) for the organization's domains.
func (c *OrgClient) ListGooglePostmasterDomainStats(ctx context.Context, params *GooglePostmasterParams) (*ListGooglePostmasterDomainStatsResponse, error) {
	return doJSON[ListGooglePostmasterDomainStatsResponse](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/analytics/google-postmaster/domain-stats", params.query()), nil)
}

// GooglePostmasterComplianceReport is Google's verdict on one Gmail bulk-sender
// requirement for a domain.
type GooglePostmasterComplianceReport struct {
	WorkspaceID int64  `json:"workspace_id"`
	Domain      string `json:"domain"`
	Date        Date   `json:"date"`
	// Requirement as named by Google (e.g. "DMARC_POLICY"); the overall verdict
	// is reported under "DELIVERABILITY_STATUS".
	Requirement string `json:"requirement"`
	// Status as named by Google (e.g. "COMPLIANT", "NEEDS_WORK").
	Status string `json:"status"`
	// Reason is Google's reason, or empty.
	Reason string `json:"reason"`
}

// ListGooglePostmasterComplianceReportsResponse is one page of compliance reports.
type ListGooglePostmasterComplianceReportsResponse struct {
	ComplianceReports []GooglePostmasterComplianceReport `json:"compliance_reports"`
	NextCursor        *string                            `json:"next_cursor,omitempty"`
}

// ListGooglePostmasterComplianceReports retrieves Google Postmaster Tools
// verdicts on the Gmail bulk-sender requirements for the organization's domains.
func (c *OrgClient) ListGooglePostmasterComplianceReports(ctx context.Context, params *GooglePostmasterParams) (*ListGooglePostmasterComplianceReportsResponse, error) {
	q := params.query()
	if params != nil && params.LatestOnly {
		q.Set("latest_only", "true")
	}
	return doJSON[ListGooglePostmasterComplianceReportsResponse](ctx, &c.apiClient, http.MethodGet, withQuery(c.baseURL+"/v1/analytics/google-postmaster/compliance-reports", q), nil)
}
