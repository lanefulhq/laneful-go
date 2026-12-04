[![Go Reference](https://pkg.go.dev/badge/github.com/lanefulhq/laneful-go/v2.svg)](https://pkg.go.dev/github.com/lanefulhq/laneful-go/v2)
---

# Laneful Go Client

A Go client library for the Laneful API.

## Installation

```bash
go get github.com/lanefulhq/laneful-go/v2
```

## Quick Start

```go
package main

import (
    "context"
    "log"

    laneful "github.com/lanefulhq/laneful-go/v2"
)

func main() {
    client := laneful.NewLanefulClient("https://custom-endpoint.send.laneful.net", "your-auth-token")

    email := laneful.Email{
        From: laneful.Address{
            Email: "sender@example.com",
            Name:  "Your Name",
        },
        To: []laneful.Address{
            {Email: "recipient@example.com", Name: "Recipient Name"},
        },
        Subject:     "Hello from Laneful",
        TextContent: "This is a test email.",
        HTMLContent: "<h1>This is a test email.</h1>",
    }

    resp, err := client.SendEmail(context.Background(), email)
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Email sent successfully: %s", resp.Status)
}
```

## Features

- Send single or multiple emails
- Support for plain text and HTML content
- Email templates with dynamic data
- File attachments
- Email tracking (opens, clicks, unsubscribes)
- Custom headers
- Scheduled sending
- Webhook data
- Reply-to addresses
- Domain management (list, create, verify, update email track, delete)

## Upgrading from v1

v2 splits the client in two, because the sending API and the organization API are on different hosts
and take different API keys. A v1 client pointed at one host could not call the other's methods.

- Import `github.com/lanefulhq/laneful-go/v2`.
- Sending is unchanged: `NewLanefulClient(sendingBaseURL, key)` with `SendEmail`, `SendEmails` and `SendEmailsWithOptions`.
- Every organization method (domains, unsubscribe groups, analytics and the rest) moved to `OrgClient`.
  Replace `laneful.NewLanefulClient("https://api.laneful.net", key)` with `laneful.NewOrgClient(key)`.

## API Reference

### Creating a Client

Laneful has two APIs on different hosts, so the SDK has two clients:

| Client | Host | API key type | Use it for |
| --- | --- | --- | --- |
| `LanefulClient` | your account's sending host, e.g. `https://your-endpoint.send.laneful.net` | `send_only` or `full_access` | sending email |
| `OrgClient` | `https://api.laneful.net` | `api_only`, `read_only` or `full_access` | workspaces, lanes, tracks, domains, unsubscribe groups, webhooks, suppressions, API keys, usage and analytics |

```go
client := laneful.NewLanefulClient(sendingBaseURL, sendKey)
org := laneful.NewOrgClient(orgKey) // https://api.laneful.net
```

Only a `full_access` key works with both. An organization API key scoped to one workspace can only call
that workspace's endpoints; the organization-wide ones (workspaces, lanes, tracks, usage and analytics)
need a key for the whole organization.

A `read_only` key can call only the methods that read (GET), and can't read a webhook's signing
secret; anything else is rejected with a 403.

`NewOrgClientWithBaseURL(baseURL, orgKey)` points the organization client at another host, such as a test server.

### Sending Emails

#### Single Email

```go
resp, err := client.SendEmail(ctx, email)
```

#### Multiple Emails

```go
resp, err := client.SendEmails(ctx, []laneful.Email{email1, email2})
```

#### Mail Settings

Use `SendEmailsWithOptions` to pass request-level mail settings:

```go
resp, err := client.SendEmailsWithOptions(ctx, &laneful.EmailRequest{
    Emails: []laneful.Email{email},
    MailSettings: &laneful.MailSettings{
        SandboxMode:      true, // Validate the request without persisting or sending
        ReturnMessageIds: true, // Include message IDs in resp.MessageIds
    },
})
```

Set `SkipSuppressions` to send even to addresses on the workspace's bounce and unsubscribe suppression lists, for senders that keep their own suppression list. Sandbox mode skips validation of the emails and the API key, and returning message IDs needs exactly one recipient per email. A send that fails with HTTP 408 may already have been partly accepted: retry it with the same idempotency key.


#### Duplicate Send Protection

Set `IdempotencyKey` (1 to 36 bytes) and reuse it when you retry a send, for example after a timeout. The client does not retry on its own.

```go
resp, err := client.SendEmailsWithOptions(ctx, &laneful.EmailRequest{
    Emails:       []laneful.Email{email},
    MailSettings: &laneful.MailSettings{IdempotencyKey: fmt.Sprintf("order-%d", orderID)},
})
```

Laneful remembers a key per organization for one hour. A repeated request with the same key gets status `accepted` with no message IDs and sends nothing, even if the emails differ, so use a new key for every distinct send. Detection is best effort. A request that fails with HTTP 500 doesn't keep its key, so a retry with it is processed as a new request: before resending after a 500, check your webhook events (a `request` event means Laneful accepted the email). Sandbox mode requests are not deduplicated. A key longer than 36 bytes returns an error before any request is sent.

### Verifying Webhook Signatures

Verify the raw request body against the `x-webhook-signature` header, which is accepted as bare hex or `sha256=<hex>`:

```go
body, _ := io.ReadAll(r.Body)
if !laneful.VerifyWebhookSignature(webhookSecret, string(body), r.Header.Get("x-webhook-signature")) {
    http.Error(w, "invalid signature", http.StatusUnauthorized)
    return
}
```

See [`examples/webhooks/receive_webhooks.go`](examples/webhooks/receive_webhooks.go) for a runnable receiver (`LANEFUL_WEBHOOK_SECRET=... go run ./examples/webhooks`).

## Examples

### Template Email

```go
email := laneful.Email{
    From: laneful.Address{Email: "sender@example.com"},
    To: []laneful.Address{{Email: "user@example.com"}},
    Subject: "Welcome!", // Required, also for template emails
    TemplateID: "welcome-template",
    TemplateData: map[string]interface{}{
        "name": "John Doe",
        "company": "Acme Corp",
    },
}
```

### Email with Attachments

```go
email := laneful.Email{
    From: laneful.Address{Email: "sender@example.com"},
    To: []laneful.Address{{Email: "user@example.com"}},
    Subject: "Document Attached",
    TextContent: "Please find the document attached.",
    Attachments: []laneful.Attachment{
        {
            FileName:    "document.pdf",
            Content:     "base64-encoded-content",
            ContentType: "application/pdf",
        },
    },
}
```

### Scheduled Email

```go
email := laneful.Email{
    From: laneful.Address{Email: "sender@example.com"},
    To: []laneful.Address{{Email: "user@example.com"}},
    Subject: "Scheduled Email",
    TextContent: "This email was scheduled.",
    SendTime: time.Now().Add(24 * time.Hour).Unix(),
}
```

### Email with Tracking

```go
email := laneful.Email{
    From: laneful.Address{Email: "sender@example.com"},
    To: []laneful.Address{{Email: "user@example.com"}},
    Subject: "Tracked Email",
    HTMLContent: "<p>This email is tracked.</p>",
    Tracking: &laneful.TrackingSettings{
        Opens:        true,
        Clicks:       true,
        Unsubscribes: true,
    },
}
```

Without `Tracking`, the request carries no tracking settings and Laneful tracks opens, clicks and unsubscribes. Once you set `Tracking`, every `TrackingSettings` field you leave out is sent as `false`, so set all three to keep open, click and unsubscribe tracking on.

## Domain Management

Manage a workspace's sending domains with the organization client:

```go
org := laneful.NewOrgClient(orgKey)
```

### List, create, inspect, verify, and delete

```go
// List (paginated: pass Cursor from the previous response's Pagination.NextCursor)
list, err := org.ListDomains(ctx, workspaceID, &laneful.ListDomainsParams{Limit: 50})

// Create
d, err := org.CreateDomain(ctx, workspaceID, &laneful.CreateDomainRequest{
    Domain:     "mydomain.com",
    Tracking:   "tracking",
    ReturnPath: "return-path",
})

// Get one
d, err = org.GetDomain(ctx, workspaceID, "mydomain.com")

// Trigger DNS verification
d, err = org.VerifyDomain(ctx, workspaceID, "mydomain.com")

// Delete
_, err = org.DeleteDomain(ctx, workspaceID, "mydomain.com")
```

### Update the email track

`UpdateDomain` changes a domain's email track after creation, without deleting and
recreating the domain (which would require re-verifying DNS). `EmailTrackID` is a
`*string` so you can distinguish three cases:

```go
// Set the track
trackID := "e59f0a35-05bc-4516-b585-c06f69c3e67e"
d, err := org.UpdateDomain(ctx, workspaceID, "mydomain.com", &laneful.UpdateDomainRequest{
    EmailTrackID: &trackID,
})

// Clear the track (fall back to the default) — send an empty string
empty := ""
d, err = org.UpdateDomain(ctx, workspaceID, "mydomain.com", &laneful.UpdateDomainRequest{
    EmailTrackID: &empty,
})

// Leave the track unchanged — pass nil (the zero value)
```

See [`examples/domains`](examples/domains) for a runnable sample.

## Deliverability Analytics

Organization-level endpoints for monitoring deliverability, on the organization client:

```go
org := laneful.NewOrgClient(orgKey)
```

All three are paginated: pass a `cursor` (from the previous response's
`NextCursor`) and an optional `Limit` (default 50, max 200). Dates are
`time.Time` values sent as UTC calendar days; leave them zero to use the API
defaults. See [`examples/analytics`](examples/analytics) for a runnable sample.

### Domain Spam Ratio Radar

Domains whose spam complaint ratio reached a critical level (≥ 0.1% of delivered
messages) at a mailbox provider on a given day.

```go
res, err := org.ListDomainSpamRatioRadar(ctx, &laneful.ListDomainSpamRatioRadarParams{
    WorkspaceIDs: []int64{1, 2}, // optional; empty = all workspaces
    Domain:       "example.com", // optional
    StartDate:    time.Now().AddDate(0, 0, -7),
    EndDate:      time.Now(),
})
for _, e := range res.Radar {
    fmt.Printf("%s %s @ %s: %.3f%%\n", e.Date, e.Domain, e.Esp, e.SpamRatio)
}
```

### Google Postmaster Spam Reports

Daily Gmail spam-rate reports from Google Postmaster Tools.

```go
res, err := org.ListGooglePostmasterSpamReports(ctx, &laneful.ListGooglePostmasterSpamReportsParams{
    Domain: "example.com", // optional
})
for _, r := range res.SpamReports {
    fmt.Printf("%s %s: %.3f%%\n", r.Date, r.Domain, r.SpamRatio)
}
```

### Microsoft SNDS Reports

Daily Microsoft SNDS reports for the organization's sending IPs, including the
spam-filter verdict (`SndsFilterGreen`/`Yellow`/`Red`, empty when unknown).

```go
res, err := org.ListSndsReports(ctx, &laneful.ListSndsReportsParams{
    IP: "203.0.113.5", // optional
})
for _, r := range res.SndsReports {
    fmt.Printf("%s %s: filter=%s complaint=%.3f%% traps=%d\n",
        r.Date, r.IP, r.FilterResult, r.ComplaintRate, r.TrapHits)
}
```

### Workspaces, lanes, tracks, webhooks, suppressions and API keys

`OrgClient` covers the whole Organization API. Lanes are sending paths (a dedicated IP or your own SMTP relay), tracks group lanes, and an API key sends through a track. Webhooks are limited to 5 per workspace; creating one returns its signing secret, and updating one replaces it whole, so a batch mode or transformation type you leave out resets to `false` and `laneful`. A new API key's secret is only returned when it is created. For a relay lane, TLS on means TLS from the start of the connection (implicit TLS, usually port 465); leave it off for STARTTLS (usually port 587).

```go
ws, err := org.CreateWorkspace(ctx, &laneful.CreateWorkspaceRequest{Name: "Marketing"})

lane, err := org.CreateLane(ctx, &laneful.CreateLaneRequest{
    Title: "Relay", RelayLane: &laneful.CreateRelayLane{Hostname: "smtp.example.com", Username: "user", Password: "secret", Port: 465, UseTLS: true},
})
track, err := org.CreateTrack(ctx, &laneful.CreateTrackRequest{Title: "Transactional", LaneIDs: []string{lane.LaneID}})

hook, err := org.CreateWebhook(ctx, ws.WorkspaceID, &laneful.WebhookConfigRequest{
    WebhookURL: "https://example.com/hooks/laneful", EventTypes: []string{"bounce", "drop"},
})
fmt.Println(hook.SigningSecret) // verify payloads with it

key, err := org.CreateAPIKey(ctx, ws.WorkspaceID, &laneful.CreateAPIKeyRequest{Name: "Backend", TrackID: track.Track.TrackID})
fmt.Println(key.APIKey.Key) // only returned now

bounces, err := org.ListBounces(ctx, ws.WorkspaceID, &laneful.ListBouncesParams{Email: "user@example.com"})
_, err = org.DeleteBounces(ctx, ws.WorkspaceID, []string{"user@example.com"})
_, err = org.DeleteUnsubscribes(ctx, ws.WorkspaceID, []string{"user@example.com"})

stats, err := org.GetEmailStats(ctx, &laneful.TimeSeriesParams{Granularity: laneful.GranularityDay})
fleet, err := org.ListDomainFleetRadar(ctx, nil)
depth, err := org.GetQueueDepth(ctx, "")
reports, err := org.ListGooglePostmasterComplianceReports(ctx, &laneful.GooglePostmasterParams{LatestOnly: true})
```

API errors are `*laneful.APIError`, with the HTTP `StatusCode`.

Email stats count events on the UTC day they happened, so a day can show more deliveries than sends. The domain fleet radar ranks every sending domain by deliverability health (worst first), and queue depth (enterprise only) shows mail waiting for delivery per track and mailbox provider. `VerifyDomain` now returns each required DNS record with its status (`verified`, `missing`, `invalid` or `multiple_records`); it fails with 429 when checks are rate limited and 503 when DNS lookups are unavailable, so retry those later.

