package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production Autotouch AI REST API base URL.
	DefaultBaseURL = "https://app.autotouch.ai/api"
	// DefaultTimeout is the default HTTP request timeout.
	DefaultTimeout = 30 * time.Second

	maxErrorBodyBytes = 1 << 20 // 1 MiB
)

// ErrMissingAPIKey is returned when no API key is configured.
var ErrMissingAPIKey = errors.New("autotouch: api_key must not be empty")

// APIError represents a non-2xx HTTP response returned by the Autotouch API.
type APIError struct {
	StatusCode int
	Message    string
	Body       any
	RawBody    []byte
	Headers    http.Header
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("autotouch API error (HTTP %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("autotouch API error (HTTP %d)", e.StatusCode)
}

// IsNotFound reports whether err represents an HTTP 404 Not Found response.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// Option configures a Client during construction.
type Option func(*clientConfig) error

type clientConfig struct {
	httpClient *http.Client
	timeout    time.Duration
	timeoutSet bool
	userAgent  string
}

// WithHTTPClient overrides the underlying *http.Client used for API requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(cfg *clientConfig) error {
		if hc == nil {
			return errors.New("autotouch: HTTP client must not be nil")
		}
		cfg.httpClient = hc
		return nil
	}
}

// WithTimeout configures the HTTP request timeout.
func WithTimeout(d time.Duration) Option {
	return func(cfg *clientConfig) error {
		if d <= 0 {
			return errors.New("autotouch: timeout must be positive")
		}
		cfg.timeout = d
		cfg.timeoutSet = true
		return nil
	}
}

// WithUserAgent sets the User-Agent header sent with API requests.
func WithUserAgent(ua string) Option {
	return func(cfg *clientConfig) error {
		trimmed := strings.TrimSpace(ua)
		if trimmed == "" {
			return errors.New("autotouch: user agent must not be empty")
		}
		cfg.userAgent = trimmed
		return nil
	}
}

// Client is a concurrent-safe HTTP client for the Autotouch AI REST API.
type Client struct {
	apiKey     string
	baseURL    string
	userAgent  string
	httpClient *http.Client
}

// NewClient creates a new Autotouch REST API client.
// If baseURL is empty, DefaultBaseURL is used.
func NewClient(apiKey, baseURL string, opts ...Option) (*Client, error) {
	cleanedKey := strings.TrimSpace(apiKey)
	if cleanedKey == "" {
		return nil, ErrMissingAPIKey
	}

	cleanedBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if cleanedBase == "" {
		cleanedBase = DefaultBaseURL
	}
	parsed, err := url.Parse(cleanedBase)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("autotouch: invalid base_url %q", baseURL)
	}

	cfg := &clientConfig{
		timeout:   DefaultTimeout,
		userAgent: "terraform-provider-autotouch",
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(cfg); err != nil {
			return nil, err
		}
	}

	var hc *http.Client
	if cfg.httpClient != nil {
		if cfg.timeoutSet {
			copied := *cfg.httpClient
			copied.Timeout = cfg.timeout
			hc = &copied
		} else {
			hc = cfg.httpClient
		}
	} else {
		hc = &http.Client{Timeout: cfg.timeout}
	}

	return &Client{
		apiKey:     cleanedKey,
		baseURL:    cleanedBase,
		userAgent:  cfg.userAgent,
		httpClient: hc,
	}, nil
}

// BaseURL returns the normalized API base URL without a trailing slash.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// String implements fmt.Stringer without ever exposing the API key.
func (c *Client) String() string {
	return fmt.Sprintf("client.Client{baseURL:%q}", c.baseURL)
}

// Do executes an authenticated JSON request against path (relative to BaseURL)
// and decodes any JSON response into out when out is non-nil.
func (c *Client) Do(ctx context.Context, method, path string, reqBody any, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}

	normalizedPath := path
	if !strings.HasPrefix(normalizedPath, "/") {
		normalizedPath = "/" + normalizedPath
	}
	fullURL := c.baseURL + normalizedPath

	var bodyReader io.Reader
	if reqBody != nil {
		encoded, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("autotouch: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("autotouch: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("autotouch: %s %s: %w", req.Method, normalizedPath, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		rawErr, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		decoded := decodeBodyAny(rawErr)
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    extractErrorMessage(resp.StatusCode, decoded),
			Body:       decoded,
			RawBody:    rawErr,
			Headers:    resp.Header.Clone(),
		}
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("autotouch: read response body: %w", err)
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("autotouch: decode response body: %w", err)
	}
	return nil
}

// FlexString unmarshals a JSON string, number, or null into a Go string.
// This handles API fields like employee_count that may be returned as either
// a string or a number while always serializing requests as strings.
type FlexString string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	var num json.Number
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&num); err == nil {
		*f = FlexString(num.String())
		return nil
	}
	*f = FlexString(string(trimmed))
	return nil
}

// AuthCheckResponse represents the payload returned by GET /auth/check.
type AuthCheckResponse struct {
	OK                 bool     `json:"ok"`
	AuthType           string   `json:"auth_type,omitempty"`
	UserID             string   `json:"user_id,omitempty"`
	Email              string   `json:"email,omitempty"`
	OrganizationID     string   `json:"organization_id,omitempty"`
	APIKeyID           string   `json:"api_key_id,omitempty"`
	APIKeyName         string   `json:"api_key_name,omitempty"`
	GrantedScopes      []string `json:"granted_scopes,omitempty"`
	MissingSalesScopes []string `json:"missing_sales_scopes,omitempty"`
}

// AuthCheck verifies credentials and returns key metadata via GET /auth/check.
func (c *Client) AuthCheck(ctx context.Context) (*AuthCheckResponse, error) {
	var resp AuthCheckResponse
	if err := c.Do(ctx, http.MethodGet, "/auth/check", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// EmailAddress represents an email entry attached to a Lead.
type EmailAddress struct {
	Address   string `json:"address,omitempty"`
	Email     string `json:"email,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    string `json:"status,omitempty"`
	IsPrimary bool   `json:"is_primary,omitempty"`
	Primary   bool   `json:"primary,omitempty"`
	Verified  bool   `json:"verified,omitempty"`
}

// Value returns the email string from Address or Email.
func (e EmailAddress) Value() string {
	if s := strings.TrimSpace(e.Address); s != "" {
		return s
	}
	return strings.TrimSpace(e.Email)
}

// UnmarshalJSON accepts either a JSON string or an email object.
func (e *EmailAddress) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err == nil {
		e.Address = raw
		return nil
	}
	type alias EmailAddress
	var obj alias
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	*e = EmailAddress(obj)
	return nil
}

// PhoneNumber represents a phone number entry attached to a Lead.
type PhoneNumber struct {
	Number    string `json:"number,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    string `json:"status,omitempty"`
	IsPrimary bool   `json:"is_primary,omitempty"`
	Primary   bool   `json:"primary,omitempty"`
}

// Value returns the phone number string from Number or Phone.
func (p PhoneNumber) Value() string {
	if s := strings.TrimSpace(p.Number); s != "" {
		return s
	}
	return strings.TrimSpace(p.Phone)
}

// UnmarshalJSON accepts either a JSON string or a phone number object.
func (p *PhoneNumber) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err == nil {
		p.Number = raw
		return nil
	}
	type alias PhoneNumber
	var obj alias
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	*p = PhoneNumber(obj)
	return nil
}

// Lead represents a lead record returned by the Autotouch REST API.
type Lead struct {
	ID             string         `json:"id,omitempty"`
	Email          string         `json:"email,omitempty"`
	FirstName      string         `json:"first_name,omitempty"`
	LastName       string         `json:"last_name,omitempty"`
	FullName       string         `json:"full_name,omitempty"`
	Title          string         `json:"title,omitempty"`
	CompanyName    string         `json:"company_name,omitempty"`
	CompanyDomain  string         `json:"company_domain,omitempty"`
	CompanyID      string         `json:"company_id,omitempty"`
	LinkedInURL    string         `json:"linkedin_url,omitempty"`
	PhoneNumber    string         `json:"phone_number,omitempty"`
	PrimaryPhone   string         `json:"primary_phone,omitempty"`
	EmailAddresses []EmailAddress `json:"email_addresses,omitempty"`
	PhoneNumbers   []PhoneNumber  `json:"phone_numbers,omitempty"`
	City           string         `json:"city,omitempty"`
	State          string         `json:"state,omitempty"`
	Country        string         `json:"country,omitempty"`
	Location       string         `json:"location,omitempty"`
	LeadStatus     string         `json:"lead_status,omitempty"`
	Notes          string         `json:"notes,omitempty"`
	CreatedAt      string         `json:"created_at,omitempty"`
	UpdatedAt      string         `json:"updated_at,omitempty"`
}

// UnmarshalJSON populates Lead and falls back to "_id" when "id" is absent.
func (l *Lead) UnmarshalJSON(data []byte) error {
	type alias Lead
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*l = Lead(decoded)
	if l.ID == "" {
		var raw map[string]any
		if err := json.Unmarshal(data, &raw); err == nil {
			if fallback, ok := raw["_id"].(string); ok {
				l.ID = fallback
			}
		}
	}
	return nil
}

// ResolveEmail returns the lead's primary email address, checking Email first
// and then EmailAddresses (preferring primary entries).
func (l *Lead) ResolveEmail() string {
	if l == nil {
		return ""
	}
	if s := strings.TrimSpace(l.Email); s != "" {
		return s
	}
	var first string
	for _, entry := range l.EmailAddresses {
		val := entry.Value()
		if val == "" {
			continue
		}
		if entry.IsPrimary || entry.Primary {
			return val
		}
		if first == "" {
			first = val
		}
	}
	return first
}

// ResolvePhone returns the lead's primary phone number, checking PhoneNumber,
// PrimaryPhone, and then PhoneNumbers (preferring primary entries).
func (l *Lead) ResolvePhone() string {
	if l == nil {
		return ""
	}
	if s := strings.TrimSpace(l.PhoneNumber); s != "" {
		return s
	}
	if s := strings.TrimSpace(l.PrimaryPhone); s != "" {
		return s
	}
	var first string
	for _, entry := range l.PhoneNumbers {
		val := entry.Value()
		if val == "" {
			continue
		}
		if entry.IsPrimary || entry.Primary {
			return val
		}
		if first == "" {
			first = val
		}
	}
	return first
}

// CreateLeadRequest contains fields for POST /leads/.
type CreateLeadRequest struct {
	Email         string `json:"email,omitempty"`
	FirstName     string `json:"first_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	Title         string `json:"title,omitempty"`
	CompanyName   string `json:"company_name,omitempty"`
	CompanyDomain string `json:"company_domain,omitempty"`
	LinkedInURL   string `json:"linkedin_url,omitempty"`
	PhoneNumber   string `json:"phone_number,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	Country       string `json:"country,omitempty"`
	Location      string `json:"location,omitempty"`
	LeadStatus    string `json:"lead_status,omitempty"`
	Notes         string `json:"notes,omitempty"`
}

// UpdateLeadRequest contains scalar profile fields ONLY for PUT /leads/{id}.
// Email and phone fields are intentionally excluded; use AddLeadContactChannels
// to add contact channels to an existing lead.
type UpdateLeadRequest struct {
	FirstName     string `json:"first_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	Title         string `json:"title,omitempty"`
	CompanyName   string `json:"company_name,omitempty"`
	CompanyDomain string `json:"company_domain,omitempty"`
	LinkedInURL   string `json:"linkedin_url,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	Country       string `json:"country,omitempty"`
	Location      string `json:"location,omitempty"`
	LeadStatus    string `json:"lead_status,omitempty"`
	Notes         string `json:"notes,omitempty"`
}

// ContactChannelsRequest merges emails and/or phone numbers onto an existing
// lead via POST /leads/{id}/contact-channels.
type ContactChannelsRequest struct {
	Emails []string `json:"emails,omitempty"`
	Phones []string `json:"phones,omitempty"`
}

// ContactChannelsResponse represents the response from POST /leads/{id}/contact-channels.
type ContactChannelsResponse struct {
	Lead *Lead `json:"lead,omitempty"`
}

// QueryLeadsRequest configures POST /leads/query.
type QueryLeadsRequest struct {
	Search       string         `json:"search,omitempty"`
	Filter       map[string]any `json:"filter,omitempty"`
	Limit        int            `json:"-"`
	Cursor       string         `json:"-"`
	IncludeCount *bool          `json:"include_count,omitempty"`
}

// QueryLeadsResponse is returned by POST /leads/query.
type QueryLeadsResponse struct {
	Leads      []Lead `json:"leads"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
	TotalCount *int   `json:"total_count,omitempty"`
}

// DeleteSelection is the canonical selection envelope required by
// POST /leads/delete and POST /companies/delete.
type DeleteSelection struct {
	Mode string   `json:"mode"`
	IDs  []string `json:"ids"`
}

// DeleteRequest is the canonical delete body: {"selection":{"mode":"ids","ids":[...]}}.
type DeleteRequest struct {
	Selection DeleteSelection `json:"selection"`
}

// DeleteResponse is returned by POST /leads/delete and POST /companies/delete.
type DeleteResponse struct {
	Success        bool   `json:"success,omitempty"`
	Status         string `json:"status,omitempty"`
	JobID          string `json:"job_id,omitempty"`
	TaskID         string `json:"task_id,omitempty"`
	OperationRunID string `json:"operation_run_id,omitempty"`
	MatchedCount   *int   `json:"matched_count,omitempty"`
	QueuedCount    *int   `json:"queued_count,omitempty"`
	DeletedCount   *int   `json:"deleted_count,omitempty"`
	Message        string `json:"message,omitempty"`
}

// CreateLead creates a lead via POST /leads/.
func (c *Client) CreateLead(ctx context.Context, req *CreateLeadRequest) (*Lead, error) {
	if req == nil {
		req = &CreateLeadRequest{}
	}
	var lead Lead
	if err := c.Do(ctx, http.MethodPost, "/leads/", req, &lead); err != nil {
		return nil, err
	}
	return &lead, nil
}

// GetLead retrieves a lead by ID via GET /leads/{id}.
func (c *Client) GetLead(ctx context.Context, leadID string) (*Lead, error) {
	id, err := requireNonEmpty(leadID, "leadID")
	if err != nil {
		return nil, err
	}
	var lead Lead
	if err := c.Do(ctx, http.MethodGet, "/leads/"+url.PathEscape(id), nil, &lead); err != nil {
		return nil, err
	}
	return &lead, nil
}

// UpdateLead updates scalar profile fields on an existing lead via PUT /leads/{id}.
// Never sends email or phone fields.
func (c *Client) UpdateLead(ctx context.Context, leadID string, req *UpdateLeadRequest) (*Lead, error) {
	id, err := requireNonEmpty(leadID, "leadID")
	if err != nil {
		return nil, err
	}
	if req == nil {
		req = &UpdateLeadRequest{}
	}
	var lead Lead
	if err := c.Do(ctx, http.MethodPut, "/leads/"+url.PathEscape(id), req, &lead); err != nil {
		return nil, err
	}
	return &lead, nil
}

// AddLeadContactChannels merges emails and/or phone numbers onto an existing
// lead via POST /leads/{id}/contact-channels.
func (c *Client) AddLeadContactChannels(ctx context.Context, leadID string, req *ContactChannelsRequest) (*ContactChannelsResponse, error) {
	id, err := requireNonEmpty(leadID, "leadID")
	if err != nil {
		return nil, err
	}
	if req == nil || (len(req.Emails) == 0 && len(req.Phones) == 0) {
		return nil, errors.New("autotouch: provide at least one email or phone contact channel")
	}
	var resp ContactChannelsResponse
	path := "/leads/" + url.PathEscape(id) + "/contact-channels"
	if err := c.Do(ctx, http.MethodPost, path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// QueryLeads searches and paginates leads via POST /leads/query.
func (c *Client) QueryLeads(ctx context.Context, req *QueryLeadsRequest) (*QueryLeadsResponse, error) {
	if req == nil {
		req = &QueryLeadsRequest{}
	}
	limit := req.Limit
	if limit == 0 {
		limit = 25
	}
	if limit < 0 {
		return nil, errors.New("autotouch: limit must be at least 1")
	}

	pagination := map[string]any{"limit": limit}
	if cursor := strings.TrimSpace(req.Cursor); cursor != "" {
		pagination["cursor"] = cursor
	}

	body := map[string]any{"pagination": pagination}
	if req.Search != "" {
		body["search"] = req.Search
	}
	if req.Filter != nil {
		body["filter"] = req.Filter
	}
	if req.IncludeCount != nil {
		body["include_count"] = *req.IncludeCount
	}

	var resp QueryLeadsResponse
	if err := c.Do(ctx, http.MethodPost, "/leads/query", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteLeads deletes one or more leads by ID via POST /leads/delete using the
// canonical selection body {"selection":{"mode":"ids","ids":[...]}}.
func (c *Client) DeleteLeads(ctx context.Context, leadIDs []string) (*DeleteResponse, error) {
	ids, err := normalizeIDs(leadIDs, "leadIDs")
	if err != nil {
		return nil, err
	}
	payload := DeleteRequest{
		Selection: DeleteSelection{
			Mode: "ids",
			IDs:  ids,
		},
	}
	var resp DeleteResponse
	if err := c.Do(ctx, http.MethodPost, "/leads/delete", payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Company represents a company record returned by the Autotouch REST API.
type Company struct {
	ID            string     `json:"id,omitempty"`
	Name          string     `json:"name,omitempty"`
	Domain        string     `json:"domain,omitempty"`
	Industry      string     `json:"industry,omitempty"`
	EmployeeCount FlexString `json:"employee_count,omitempty"`
	Phone         string     `json:"phone,omitempty"`
	LinkedInURL   string     `json:"linkedin_url,omitempty"`
	Location      string     `json:"location,omitempty"`
	City          string     `json:"city,omitempty"`
	State         string     `json:"state,omitempty"`
	Country       string     `json:"country,omitempty"`
	ZipCode       string     `json:"zip_code,omitempty"`
	Timezone      string     `json:"timezone,omitempty"`
	CreatedAt     string     `json:"created_at,omitempty"`
	UpdatedAt     string     `json:"updated_at,omitempty"`
}

// UnmarshalJSON populates Company and falls back to "_id" when "id" is absent.
func (c *Company) UnmarshalJSON(data []byte) error {
	type alias Company
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*c = Company(decoded)
	if c.ID == "" {
		var raw map[string]any
		if err := json.Unmarshal(data, &raw); err == nil {
			if fallback, ok := raw["_id"].(string); ok {
				c.ID = fallback
			}
		}
	}
	return nil
}

// CreateCompanyRequest contains fields for POST /companies/.
// EmployeeCount is always serialized as a JSON string per the Autotouch API contract.
type CreateCompanyRequest struct {
	Name          string `json:"name,omitempty"`
	Domain        string `json:"domain,omitempty"`
	Industry      string `json:"industry,omitempty"`
	EmployeeCount string `json:"employee_count,omitempty"`
	Phone         string `json:"phone,omitempty"`
	LinkedInURL   string `json:"linkedin_url,omitempty"`
	Location      string `json:"location,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	Country       string `json:"country,omitempty"`
	ZipCode       string `json:"zip_code,omitempty"`
	Timezone      string `json:"timezone,omitempty"`
}

// UpdateCompanyRequest contains mutable fields for PATCH /companies/{id}.
// Domain is immutable on update and intentionally omitted.
type UpdateCompanyRequest struct {
	Name          string `json:"name,omitempty"`
	Industry      string `json:"industry,omitempty"`
	EmployeeCount string `json:"employee_count,omitempty"`
	Phone         string `json:"phone,omitempty"`
	LinkedInURL   string `json:"linkedin_url,omitempty"`
	Location      string `json:"location,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	Country       string `json:"country,omitempty"`
	ZipCode       string `json:"zip_code,omitempty"`
	Timezone      string `json:"timezone,omitempty"`
}

// QueryCompaniesRequest configures POST /companies/query.
type QueryCompaniesRequest struct {
	Search        string         `json:"search,omitempty"`
	QualifiedOnly bool           `json:"qualified_only"`
	Filter        map[string]any `json:"filter,omitempty"`
	Limit         int            `json:"limit,omitempty"`
	Cursor        string         `json:"cursor,omitempty"`
}

// QueryCompaniesResponse is returned by POST /companies/query.
type QueryCompaniesResponse struct {
	Companies  []Company `json:"companies"`
	NextCursor string    `json:"next_cursor,omitempty"`
	HasMore    bool      `json:"has_more"`
	TotalCount *int      `json:"total_count,omitempty"`
	Total      *int      `json:"total,omitempty"`
}

// CreateCompany creates a company via POST /companies/.
func (c *Client) CreateCompany(ctx context.Context, req *CreateCompanyRequest) (*Company, error) {
	if req == nil {
		req = &CreateCompanyRequest{}
	}
	var company Company
	if err := c.Do(ctx, http.MethodPost, "/companies/", req, &company); err != nil {
		return nil, err
	}
	return &company, nil
}

// GetCompany retrieves a company by ID via GET /companies/{id}.
func (c *Client) GetCompany(ctx context.Context, companyID string) (*Company, error) {
	id, err := requireNonEmpty(companyID, "companyID")
	if err != nil {
		return nil, err
	}
	var company Company
	if err := c.Do(ctx, http.MethodGet, "/companies/"+url.PathEscape(id), nil, &company); err != nil {
		return nil, err
	}
	return &company, nil
}

// UpdateCompany updates mutable fields on a company via PATCH /companies/{id}.
// Never sends domain.
func (c *Client) UpdateCompany(ctx context.Context, companyID string, req *UpdateCompanyRequest) (*Company, error) {
	id, err := requireNonEmpty(companyID, "companyID")
	if err != nil {
		return nil, err
	}
	if req == nil {
		req = &UpdateCompanyRequest{}
	}
	var company Company
	if err := c.Do(ctx, http.MethodPatch, "/companies/"+url.PathEscape(id), req, &company); err != nil {
		return nil, err
	}
	return &company, nil
}

// QueryCompanies searches and paginates companies via POST /companies/query.
func (c *Client) QueryCompanies(ctx context.Context, req *QueryCompaniesRequest) (*QueryCompaniesResponse, error) {
	if req == nil {
		req = &QueryCompaniesRequest{}
	}
	limit := req.Limit
	if limit == 0 {
		limit = 25
	}
	if limit < 0 {
		return nil, errors.New("autotouch: limit must be at least 1")
	}

	body := map[string]any{
		"qualified_only": req.QualifiedOnly,
		"limit":          limit,
	}
	if req.Search != "" {
		body["search"] = req.Search
	}
	if req.Filter != nil {
		body["filter"] = req.Filter
	}
	if cursor := strings.TrimSpace(req.Cursor); cursor != "" {
		body["cursor"] = cursor
	}

	var resp QueryCompaniesResponse
	if err := c.Do(ctx, http.MethodPost, "/companies/query", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteCompanies deletes one or more companies by ID via POST /companies/delete
// using the canonical selection body {"selection":{"mode":"ids","ids":[...]}}.
func (c *Client) DeleteCompanies(ctx context.Context, companyIDs []string) (*DeleteResponse, error) {
	ids, err := normalizeIDs(companyIDs, "companyIDs")
	if err != nil {
		return nil, err
	}
	payload := DeleteRequest{
		Selection: DeleteSelection{
			Mode: "ids",
			IDs:  ids,
		},
	}
	var resp DeleteResponse
	if err := c.Do(ctx, http.MethodPost, "/companies/delete", payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func decodeBodyAny(raw []byte) any {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}
	var parsed any
	if err := json.Unmarshal(trimmed, &parsed); err == nil {
		return parsed
	}
	return string(trimmed)
}

func extractErrorMessage(statusCode int, body any) string {
	switch v := body.(type) {
	case map[string]any:
		for _, key := range []string{"detail", "message", "error"} {
			if raw, ok := v[key]; ok {
				switch msg := raw.(type) {
				case string:
					if strings.TrimSpace(msg) != "" {
						return strings.TrimSpace(msg)
					}
				default:
					if encoded, err := json.Marshal(msg); err == nil && len(encoded) > 0 {
						return string(encoded)
					}
				}
			}
		}
	case string:
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return http.StatusText(statusCode)
}

func requireNonEmpty(value, field string) (string, error) {
	cleaned := strings.TrimSpace(value)
	if cleaned == "" {
		return "", fmt.Errorf("autotouch: %s must be a non-empty string", field)
	}
	return cleaned, nil
}

func normalizeIDs(ids []string, field string) ([]string, error) {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("autotouch: %s must contain at least one non-empty ID", field)
	}
	return out, nil
}
