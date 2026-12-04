package laneful

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type recorded struct {
	method, path, query, body string
}

// newOrgServer answers every request with status and body and records it.
func newOrgServer(t *testing.T, status int, body string, rec *recorded) *OrgClient {
	return NewOrgClientWithBaseURL(newRecordingServer(t, status, body, rec), "token")
}

// newSendServer is newOrgServer for the sending client.
func newSendServer(t *testing.T, status int, body string, rec *recorded) *LanefulClient {
	return NewLanefulClient(newRecordingServer(t, status, body, rec), "token")
}

func newRecordingServer(t *testing.T, status int, body string, rec *recorded) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		*rec = recorded{r.Method, r.URL.Path, r.URL.RawQuery, string(raw)}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestOrgAPIRequests(t *testing.T) {
	ctx := context.Background()
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	tags := []string{}
	cases := []struct {
		name                             string
		call                             func(c *OrgClient) error
		method, path, query, requestBody string
	}{
		{"ListWorkspaces", func(c *OrgClient) error {
			_, err := c.ListWorkspaces(ctx, &ListWorkspacesParams{Limit: 10, FilterName: "prod"})
			return err
		}, "GET", "/v1/workspaces", "filter%5Bname%5D=prod&limit=10", ""},
		{"CreateWorkspace", func(c *OrgClient) error {
			_, err := c.CreateWorkspace(ctx, &CreateWorkspaceRequest{Name: "w"})
			return err
		}, "POST", "/v1/workspaces", "", `{"name":"w"}`},
		{"UpdateWorkspace", func(c *OrgClient) error {
			_, err := c.UpdateWorkspace(ctx, &UpdateWorkspaceRequest{WorkspaceID: 3, Name: "w"})
			return err
		}, "PUT", "/v1/workspaces", "", `{"workspace_id":3,"name":"w"}`},
		{"DeleteWorkspace", func(c *OrgClient) error { _, err := c.DeleteWorkspace(ctx, 3); return err },
			"DELETE", "/v1/workspaces/3", "", ""},
		{"ListLanes", func(c *OrgClient) error {
			_, err := c.ListLanes(ctx, &ListLanesParams{Type: LaneTypeRelay})
			return err
		}, "GET", "/v1/lanes", "type=relay", ""},
		{"CreateLane IP", func(c *OrgClient) error {
			_, err := c.CreateLane(ctx, &CreateLaneRequest{Title: "t", IPLane: &IPLane{}})
			return err
		}, "POST", "/v1/lanes", "", `{"title":"t","ip_lane":{}}`},
		{"CreateLane relay", func(c *OrgClient) error {
			_, err := c.CreateLane(ctx, &CreateLaneRequest{Title: "t", RelayLane: &CreateRelayLane{Hostname: "h", Username: "u", Password: "p", Port: 587}})
			return err
		}, "POST", "/v1/lanes", "", `{"title":"t","relay_lane":{"hostname":"h","username":"u","password":"p","port":587}}`},
		{"GetLane", func(c *OrgClient) error { _, err := c.GetLane(ctx, "l1"); return err }, "GET", "/v1/lanes/l1", "", ""},
		{"DeleteLane", func(c *OrgClient) error { _, err := c.DeleteLane(ctx, "l1"); return err }, "DELETE", "/v1/lanes/l1", "", ""},
		{"ListTracks", func(c *OrgClient) error { _, err := c.ListTracks(ctx, &ListTracksParams{Cursor: "c"}); return err },
			"GET", "/v1/tracks", "cursor=c", ""},
		{"CreateTrack", func(c *OrgClient) error {
			_, err := c.CreateTrack(ctx, &CreateTrackRequest{Title: "t", LaneIDs: []string{"l1"}})
			return err
		}, "POST", "/v1/tracks", "", `{"title":"t","lane_ids":["l1"]}`},
		{"GetTrack", func(c *OrgClient) error { _, err := c.GetTrack(ctx, "t1"); return err }, "GET", "/v1/tracks/t1", "", ""},
		{"UpdateTrack clears tags", func(c *OrgClient) error {
			_, err := c.UpdateTrack(ctx, "t1", &UpdateTrackRequest{AddLaneIDs: []string{"l2"}, Tags: &tags})
			return err
		}, "PATCH", "/v1/tracks/t1", "", `{"add_lane_ids":["l2"],"tags":[]}`},
		{"DeleteTrack", func(c *OrgClient) error { _, err := c.DeleteTrack(ctx, "t1"); return err }, "DELETE", "/v1/tracks/t1", "", ""},
		{"ListTrackLanes", func(c *OrgClient) error {
			_, err := c.ListTrackLanes(ctx, "t1", &ListLanesParams{Limit: 5})
			return err
		},
			"GET", "/v1/tracks/t1/lanes", "limit=5", ""},
		{"GetEmailUsage", func(c *OrgClient) error {
			_, err := c.GetEmailUsage(ctx, &TimeSeriesParams{WorkspaceIDs: []int64{1, 2}, StartDate: day, Granularity: GranularityMonth})
			return err
		}, "GET", "/v1/usage/emails", "granularity=month&start_date=2026-11-01&workspace_ids=1&workspace_ids=2", ""},
		{"GetEmailStats", func(c *OrgClient) error { _, err := c.GetEmailStats(ctx, nil); return err },
			"GET", "/v1/stats/emails", "", ""},
		{"ListWebhooks", func(c *OrgClient) error { _, err := c.ListWebhooks(ctx, 1); return err }, "GET", "/v1/workspaces/1/webhooks", "", ""},
		{"CreateWebhook", func(c *OrgClient) error {
			_, err := c.CreateWebhook(ctx, 1, &WebhookConfigRequest{WebhookURL: "https://x", EventTypes: []string{}})
			return err
		}, "POST", "/v1/workspaces/1/webhooks", "", `{"webhook_url":"https://x","event_types":[],"batch_mode":false}`},
		{"GetWebhook", func(c *OrgClient) error { _, err := c.GetWebhook(ctx, 1, 9); return err }, "GET", "/v1/workspaces/1/webhooks/9", "", ""},
		{"UpdateWebhook", func(c *OrgClient) error {
			_, err := c.UpdateWebhook(ctx, 1, 9, &WebhookConfigRequest{WebhookURL: "https://x", EventTypes: []string{"bounce"}, BatchMode: true, TransformationType: TransformationSendgrid})
			return err
		}, "PATCH", "/v1/workspaces/1/webhooks/9", "", `{"webhook_url":"https://x","event_types":["bounce"],"batch_mode":true,"transformation_type":"sendgrid"}`},
		{"DeleteWebhook", func(c *OrgClient) error { _, err := c.DeleteWebhook(ctx, 1, 9); return err }, "DELETE", "/v1/workspaces/1/webhooks/9", "", ""},
		{"GetWebhookSecret", func(c *OrgClient) error { _, err := c.GetWebhookSecret(ctx, 1, 9); return err }, "GET", "/v1/workspaces/1/webhooks/9/secret", "", ""},
		{"ListBounces", func(c *OrgClient) error {
			_, err := c.ListBounces(ctx, 1, &ListBouncesParams{Email: "a@b.c"})
			return err
		},
			"GET", "/v1/workspaces/1/bounces", "email=a%40b.c", ""},
		{"DeleteBounces", func(c *OrgClient) error { _, err := c.DeleteBounces(ctx, 1, []string{"a@b.c"}); return err },
			"DELETE", "/v1/workspaces/1/bounces", "", `{"emails":["a@b.c"]}`},
		{"ListUnsubscribes", func(c *OrgClient) error {
			_, err := c.ListUnsubscribes(ctx, 1, &ListUnsubscribesParams{UnsubscribeGroupID: 4})
			return err
		}, "GET", "/v1/workspaces/1/unsubscribes", "unsubscribe_group_id=4", ""},
		{"DeleteUnsubscribes", func(c *OrgClient) error { _, err := c.DeleteUnsubscribes(ctx, 1, []string{"a@b.c"}); return err },
			"DELETE", "/v1/workspaces/1/unsubscribes", "", `{"emails":["a@b.c"]}`},
		{"ListAPIKeys", func(c *OrgClient) error { _, err := c.ListAPIKeys(ctx, 1); return err }, "GET", "/v1/workspaces/1/api_keys", "", ""},
		{"CreateAPIKey", func(c *OrgClient) error {
			_, err := c.CreateAPIKey(ctx, 1, &CreateAPIKeyRequest{Name: "k", TrackID: "t1"})
			return err
		}, "POST", "/v1/workspaces/1/api_keys", "", `{"name":"k","track_id":"t1"}`},
		{"GetAPIKey", func(c *OrgClient) error { _, err := c.GetAPIKey(ctx, 1, "k1"); return err }, "GET", "/v1/workspaces/1/api_keys/k1", "", ""},
		{"UpdateAPIKey", func(c *OrgClient) error {
			_, err := c.UpdateAPIKey(ctx, 1, "k1", &UpdateAPIKeyRequest{Name: "n"})
			return err
		}, "PATCH", "/v1/workspaces/1/api_keys/k1", "", `{"name":"n"}`},
		{"DeleteAPIKey", func(c *OrgClient) error { _, err := c.DeleteAPIKey(ctx, 1, "k1"); return err }, "DELETE", "/v1/workspaces/1/api_keys/k1", "", ""},
		{"ListDomainFleetRadar", func(c *OrgClient) error {
			_, err := c.ListDomainFleetRadar(ctx, &ListDomainFleetRadarParams{Days: 7})
			return err
		}, "GET", "/v1/analytics/radar/domain-fleet", "days=7", ""},
		{"GetQueueDepth", func(c *OrgClient) error { _, err := c.GetQueueDepth(ctx, "t1"); return err },
			"GET", "/v1/analytics/queue-depth", "track_id=t1", ""},
		{"ListGooglePostmasterDomainStats", func(c *OrgClient) error {
			_, err := c.ListGooglePostmasterDomainStats(ctx, &GooglePostmasterParams{Domain: "example.com", EndDate: day})
			return err
		}, "GET", "/v1/analytics/google-postmaster/domain-stats", "domain=example.com&end_date=2026-11-01", ""},
		{"ListGooglePostmasterComplianceReports", func(c *OrgClient) error {
			_, err := c.ListGooglePostmasterComplianceReports(ctx, &GooglePostmasterParams{LatestOnly: true})
			return err
		}, "GET", "/v1/analytics/google-postmaster/compliance-reports", "latest_only=true", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rec recorded
			client := newOrgServer(t, http.StatusOK, `{}`, &rec)
			if err := tc.call(client); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rec.method != tc.method || rec.path != tc.path || rec.query != tc.query || rec.body != tc.requestBody {
				t.Errorf("got %s %s?%s %s, want %s %s?%s %s", rec.method, rec.path, rec.query, rec.body,
					tc.method, tc.path, tc.query, tc.requestBody)
			}
		})
	}
}

func TestOrgAPIDecodesResponses(t *testing.T) {
	ctx := context.Background()
	var rec recorded

	c := newOrgServer(t, 200, `{"domain":"example.com","verified":true,"dns_records":[{"purpose":"dmarc","type":"TXT","name":"_dmarc.example.com.","value":"v=DMARC1;p=none;","required":true,"verified":true,"status":"verified","reports_to_laneful":false}]}`, &rec)
	d, err := c.VerifyDomain(ctx, 1, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	r := d.DNSRecords[0]
	if r.Purpose != DNSRecordDmarc || r.Status != DNSRecordStatusVerified || r.ReportsToLaneful == nil || *r.ReportsToLaneful {
		t.Errorf("unexpected dns record %+v", r)
	}

	c = newOrgServer(t, 200, `{"webhook":{"webhook_id":9,"webhook_url":"https://x","event_types":[],"batch_mode":false,"transformation_type":"laneful"},"signing_secret":"s3cr3t"}`, &rec)
	w, err := c.CreateWebhook(ctx, 1, &WebhookConfigRequest{WebhookURL: "https://x"})
	if err != nil || w.SigningSecret != "s3cr3t" || w.Webhook.WebhookID != 9 {
		t.Errorf("CreateWebhook = %+v, %v", w, err)
	}

	c = newOrgServer(t, 200, `{"start_date":"2026-11-01","end_date":"2026-11-02","granularity":"day","total":{"sent":5,"delivered":4,"hard_bounces":1,"soft_bounces":0,"drops":0,"spam_complaints":0,"unsubscribes":0,"opens":2,"clicks":1},"stats":[{"start_date":"2026-11-01","end_date":"2026-11-01","sent":5,"delivered":4,"hard_bounces":1,"soft_bounces":0,"drops":0,"spam_complaints":0,"unsubscribes":0,"opens":2,"clicks":1}]}`, &rec)
	s, err := c.GetEmailStats(ctx, nil)
	if err != nil || s.Total.Delivered != 4 || s.Stats[0].Opens != 2 || s.Stats[0].StartDate.String() != "2026-11-01" {
		t.Errorf("GetEmailStats = %+v, %v", s, err)
	}

	c = newOrgServer(t, 200, `{"enabled":true,"complete":false,"tracks":{"t1":{"total":120,"isp":{"Gmail":80,"Outlook":40}}}}`, &rec)
	q, err := c.GetQueueDepth(ctx, "")
	if err != nil || q.Complete || q.Tracks["t1"].ISP["Gmail"] != 80 {
		t.Errorf("GetQueueDepth = %+v, %v", q, err)
	}

	c = newOrgServer(t, 200, `{"domains":[{"domain":"example.com","workspace_id":null,"health":"critical","daily_bands":["healthy","critical"],"reasons":[{"source":"postmaster_spam","band":"critical","day":"2026-11-02","value":"0.42%","detail":""}],"first_in_band_at":"2026-11-02","computed_at":"2026-11-02T10:00:00Z"}]}`, &rec)
	f, err := c.ListDomainFleetRadar(ctx, nil)
	if err != nil || f.Domains[0].Health != HealthCritical || f.Domains[0].WorkspaceID != nil || f.Domains[0].FirstInBandAt == nil {
		t.Errorf("ListDomainFleetRadar = %+v, %v", f, err)
	}
}

func TestAPIErrorCarriesStatus(t *testing.T) {
	var rec recorded
	c := newOrgServer(t, http.StatusServiceUnavailable, `{"error":"certificate not issued yet"}`, &rec)
	_, err := c.VerifyDomain(context.Background(), 1, "example.com")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 503 || apiErr.Message != "certificate not issued yet" {
		t.Fatalf("err = %#v", err)
	}
	if err.Error() != "API error: certificate not issued yet" {
		t.Errorf("Error() = %q", err.Error())
	}

	s := newSendServer(t, http.StatusRequestTimeout, `{"error":"Request timed out"}`, &rec)
	_, err = s.SendEmail(context.Background(), testEmail())
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 408 {
		t.Fatalf("send err = %#v", err)
	}
}

func TestOrgClientDefaultsToOrgHost(t *testing.T) {
	if c := NewOrgClient("token"); c.baseURL != DefaultOrgBaseURL || DefaultOrgBaseURL != "https://api.laneful.net" {
		t.Errorf("baseURL = %q", c.baseURL)
	}
}

func TestSendEmailsSkipSuppressions(t *testing.T) {
	var rec recorded
	c := newSendServer(t, 200, `{"status":"accepted"}`, &rec)
	_, err := c.SendEmailsWithOptions(context.Background(), &EmailRequest{
		Emails:       []Email{testEmail()},
		MailSettings: &MailSettings{SkipSuppressions: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `"mail_settings":{"skip_suppressions":true}`
	if !strings.Contains(rec.body, want) {
		t.Errorf("body %s does not contain %s", rec.body, want)
	}
}

func TestAPIErrorReadsErrorAndMessage(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   string
	}{
		{400, `{"message":"request body has an error"}`, "request body has an error"},
		{400, `{"error":"relay_auth_failed","message":"SMTP authentication failed"}`, "relay_auth_failed: SMTP authentication failed"},
		{404, `{"code":404,"error":"Workspace not found"}`, "Workspace not found"},
	}
	for _, tc := range cases {
		var rec recorded
		c := newOrgServer(t, tc.status, tc.body, &rec)
		_, err := c.DeleteWorkspace(context.Background(), 9)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.Message != tc.want {
			t.Errorf("body %s: err = %#v", tc.body, err)
		}
	}
}
