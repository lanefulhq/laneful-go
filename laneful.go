package laneful

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	version   = "2.0.0"
	userAgent = "laneful-go/" + version
)

// Address represents an email address with an optional name
type Address struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// Attachment represents an email attachment
type Attachment struct {
	FileName    string `json:"file_name,omitempty"`
	Content     string `json:"content,omitempty"`
	ContentType string `json:"content_type"`
	InlineID    string `json:"inline_id,omitempty"`
}

// TrackingSettings controls email tracking and unsubscribe settings
type TrackingSettings struct {
	Opens                bool    `json:"opens"`
	Clicks               bool    `json:"clicks"`
	Unsubscribes         bool    `json:"unsubscribes"`
	UnsubscribeGroupID   *int64  `json:"unsubscribe_group_id,omitempty"`
	UnsubscribeGroupName *string `json:"unsubscribe_group_name,omitempty"`
}

// MailSettings represents additional settings for the email
type MailSettings struct {
	// SandboxMode accepts the request without validating the emails or the API key;
	// nothing is stored or sent.
	SandboxMode bool `json:"sandbox_mode,omitempty"`
	// ReturnMessageIds adds MessageIds to the response, one per email in request order.
	// Every email must then have exactly one recipient across To, CC and BCC.
	ReturnMessageIds bool `json:"return_message_ids,omitempty"`
	// IdempotencyKey protects against duplicate sends (1 to 36 bytes; empty means unset).
	// Laneful accepts a key once per organization for one hour: a repeated request with
	// the same key is answered with status "accepted" (and no message IDs) and sends nothing.
	// The request body isn't compared, so use a new key for every distinct request.
	// After a timeout (HTTP 408) retry with the same key.
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	// SkipSuppressions sends every email in the request even to recipients on the
	// suppression list (hard bounces and unsubscribes, global or from the email's
	// unsubscribe group). Use it only for mail the recipient must get regardless,
	// such as password resets or legal notices: it can hurt sender reputation, and
	// sending marketing mail to unsubscribed addresses can break anti-spam laws.
	// The suppression list itself doesn't change, and unsubscribe links and headers
	// still follow Tracking.Unsubscribes.
	SkipSuppressions bool `json:"skip_suppressions,omitempty"`
}

// Email represents a single email to be sent
type Email struct {
	FromHeader   Address                `json:"from_header,omitempty"`
	From         Address                `json:"from"`
	To           []Address              `json:"to,omitempty"`
	CC           []Address              `json:"cc,omitempty"`
	BCC          []Address              `json:"bcc,omitempty"`
	Subject      string                 `json:"subject,omitempty"`
	TextContent  string                 `json:"text_content,omitempty"`
	HTMLContent  string                 `json:"html_content,omitempty"`
	TemplateID   string                 `json:"template_id,omitempty"`
	TemplateData map[string]interface{} `json:"template_data,omitempty"`
	Attachments  []Attachment           `json:"attachments,omitempty"`
	Headers      map[string]string      `json:"headers,omitempty"`
	ReplyTo      *Address               `json:"reply_to,omitempty"`
	SendTime     int64                  `json:"send_time,omitempty"`
	// WebhookData is returned in this email's webhook events: at most 20 keys, keys up to
	// 50 bytes and values up to 100 bytes (UTF-8). SendEmailsWithOptions checks these limits.
	WebhookData map[string]string `json:"webhook_data,omitempty"`
	Tag         string            `json:"tag,omitempty"`
	Tracking    *TrackingSettings `json:"tracking,omitempty"`
}

// EmailRequest represents the request body for sending emails
type EmailRequest struct {
	Emails       []Email       `json:"emails"`
	MailSettings *MailSettings `json:"mail_settings,omitempty"`
}

// ApiResponse represents a successful API response
type ApiResponse struct {
	Status     string   `json:"status"`
	MessageIds []string `json:"message_ids,omitempty"`
}

// ApiErrorResponse represents an error API response. Most errors carry Error; request-validation
// errors and unknown routes on the organization API carry Message; a failed lane creation has
// both, an error code and a message.
type ApiErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// text is the error's message: the error, the message, or "error: message" when both differ.
func (r ApiErrorResponse) text() string {
	if r.Error != "" && r.Message != "" && r.Error != r.Message {
		return r.Error + ": " + r.Message
	}
	if r.Error != "" {
		return r.Error
	}
	return r.Message
}

// APIError is returned when the API answers with a non-2xx status. Use errors.As
// to read the status code, for example to retry a 429 or 503 from VerifyDomain or
// a 408 from SendEmails (with the same idempotency key).
type APIError struct {
	// StatusCode is the HTTP status of the response.
	StatusCode int
	// Message is the API's error message; empty when the body had none.
	Message string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("API error: status %d", e.StatusCode)
	}
	return "API error: " + e.Message
}

// newAPIError reads the error body of a non-2xx response.
func newAPIError(resp *http.Response) *APIError {
	var errResp ApiErrorResponse
	_ = json.NewDecoder(resp.Body).Decode(&errResp)
	return &APIError{StatusCode: resp.StatusCode, Message: errResp.text()}
}

// DefaultOrgBaseURL is the host of the organization API.
const DefaultOrgBaseURL = "https://api.laneful.net"

// apiClient holds what both clients need to call an API host.
type apiClient struct {
	baseURL    string
	httpClient *http.Client
	authToken  string
}

func newAPIClient(baseURL, authToken string) apiClient {
	insecure := false
	return apiClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: insecure,
				},
			},
		},
		authToken: authToken,
	}
}

// LanefulClient sends email through the sending API. Create it with your
// account's sending host and a send_only or full_access API key. To manage
// workspaces, domains, lanes and the rest, use OrgClient.
type LanefulClient struct {
	apiClient
}

// NewLanefulClient creates a sending client for baseURL, your account's
// sending host (for example https://your-endpoint.send.laneful.net).
func NewLanefulClient(baseURL, authToken string) *LanefulClient {
	return &LanefulClient{newAPIClient(baseURL, authToken)}
}

// OrgClient calls the organization API: workspaces, lanes, tracks, domains,
// unsubscribe groups, webhooks, suppressions, API keys, usage and analytics.
// It needs an api_only, read_only or full_access API key; a key scoped to one workspace
// can only call that workspace's endpoints.
type OrgClient struct {
	apiClient
}

// NewOrgClient creates an organization API client for https://api.laneful.net.
func NewOrgClient(authToken string) *OrgClient {
	return NewOrgClientWithBaseURL(DefaultOrgBaseURL, authToken)
}

// NewOrgClientWithBaseURL creates an organization API client for another host,
// such as a test server.
func NewOrgClientWithBaseURL(baseURL, authToken string) *OrgClient {
	return &OrgClient{newAPIClient(baseURL, authToken)}
}

// SendEmails sends one or more emails through the email service
func (c *LanefulClient) SendEmailsWithOptions(ctx context.Context, request *EmailRequest) (*ApiResponse, error) {
	if request.MailSettings != nil && len(request.MailSettings.IdempotencyKey) > 36 {
		return nil, fmt.Errorf("idempotency_key must contain between 1 and 36 bytes")
	}
	for _, email := range request.Emails {
		if err := validateWebhookData(email.WebhookData); err != nil {
			return nil, err
		}
	}

	reqBody := *request

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/email/send", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.authToken)
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, newAPIError(resp)
	}

	var apiResp ApiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &apiResp, nil
}

// validateWebhookData applies the send API's webhook_data limits: at most 20 keys,
// keys up to 50 bytes and values up to 100 bytes (UTF-8, so "é" counts as 2).
func validateWebhookData(data map[string]string) error {
	if len(data) > 20 {
		return fmt.Errorf("webhook data cannot have more than 20 keys")
	}
	for key, value := range data {
		if len(key) > 50 {
			return fmt.Errorf("webhook data keys cannot exceed 50 bytes (UTF-8)")
		}
		if len(value) > 100 {
			return fmt.Errorf("webhook data values cannot exceed 100 bytes (UTF-8)")
		}
	}
	return nil
}

func (c *LanefulClient) SendEmails(ctx context.Context, emails []Email) (*ApiResponse, error) {
	return c.SendEmailsWithOptions(ctx, &EmailRequest{
		Emails: emails,
	})
}

// SendEmail is a convenience method to send a single email
func (c *LanefulClient) SendEmail(ctx context.Context, email Email) (*ApiResponse, error) {
	return c.SendEmails(ctx, []Email{email})
}
