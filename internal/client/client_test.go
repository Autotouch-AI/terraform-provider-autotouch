package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServerClient(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	c, err := NewClient("test-api-key-123", srv.URL, WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return c, srv
}

func assertStandardHeaders(t *testing.T, r *http.Request) {
	t.Helper()
	if got := r.Header.Get("Authorization"); got != "Bearer test-api-key-123" {
		t.Errorf("Authorization header = %q, want %q", got, "Bearer test-api-key-123")
	}
	if got := r.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept header = %q, want %q", got, "application/json")
	}
	if got := r.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type header = %q, want %q", got, "application/json")
	}
}

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient("", ""); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}

	if _, err := NewClient("key", "ftp://invalid.example.com"); err == nil {
		t.Fatal("expected error for invalid base_url scheme")
	}

	c, err := NewClient("key", "https://app.autotouch.ai/api/")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if got := c.BaseURL(); got != DefaultBaseURL {
		t.Fatalf("BaseURL() = %q, want %q", got, DefaultBaseURL)
	}
	if strings.Contains(c.String(), "key") {
		t.Fatalf("Client.String() leaked API key: %q", c.String())
	}
}

func TestAuthCheck(t *testing.T) {
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertStandardHeaders(t, r)
		if r.Method != http.MethodGet || r.URL.Path != "/auth/check" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"ok": true,
			"auth_type": "api_key",
			"user_id": "usr_1",
			"email": "rep@example.com",
			"organization_id": "org_1",
			"api_key_id": "key_1",
			"api_key_name": "CI Key",
			"granted_scopes": ["leads:read", "leads:write"],
			"missing_sales_scopes": []
		}`))
	})

	resp, err := c.AuthCheck(context.Background())
	if err != nil {
		t.Fatalf("AuthCheck() error = %v", err)
	}
	if !resp.OK || resp.UserID != "usr_1" || resp.OrganizationID != "org_1" || resp.APIKeyID != "key_1" {
		t.Fatalf("unexpected AuthCheck response: %+v", resp)
	}
	if len(resp.GrantedScopes) != 2 || resp.GrantedScopes[0] != "leads:read" {
		t.Fatalf("unexpected granted scopes: %+v", resp.GrantedScopes)
	}
}

func TestLeadEndpoints(t *testing.T) {
	t.Run("CreateLead", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPost || r.URL.Path != "/leads/" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body["email"] != "alex@acme.example" || body["first_name"] != "Alex" {
				t.Fatalf("unexpected payload: %+v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"_id":"lead_1","email":"alex@acme.example","first_name":"Alex","last_name":"Rivera","title":"VP Sales"}`))
		})

		lead, err := c.CreateLead(context.Background(), &CreateLeadRequest{
			Email:     "alex@acme.example",
			FirstName: "Alex",
			LastName:  "Rivera",
			Title:     "VP Sales",
		})
		if err != nil {
			t.Fatalf("CreateLead() error = %v", err)
		}
		if lead.ID != "lead_1" || lead.ResolveEmail() != "alex@acme.example" {
			t.Fatalf("unexpected lead: %+v", lead)
		}
	})

	t.Run("GetLead", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodGet || r.URL.Path != "/leads/lead_1" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			_, _ = w.Write([]byte(`{
				"id": "lead_1",
				"first_name": "Alex",
				"email_addresses": [{"address": "alex@acme.example", "is_primary": true}],
				"phone_numbers": [{"number": "+14155550100", "primary": true}]
			}`))
		})

		lead, err := c.GetLead(context.Background(), "lead_1")
		if err != nil {
			t.Fatalf("GetLead() error = %v", err)
		}
		if lead.ResolveEmail() != "alex@acme.example" || lead.ResolvePhone() != "+14155550100" {
			t.Fatalf("unexpected resolved channels: email=%q phone=%q", lead.ResolveEmail(), lead.ResolvePhone())
		}
	})

	t.Run("UpdateLeadScalarOnly", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPut || r.URL.Path != "/leads/lead_1" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			for _, forbidden := range []string{"email", "email_addresses", "phone", "phone_number", "phone_numbers", "primary_phone"} {
				if _, exists := body[forbidden]; exists {
					t.Fatalf("PUT /leads/{id} must never include %q, got payload: %+v", forbidden, body)
				}
			}
			if body["title"] != "CRO" {
				t.Fatalf("expected title=CRO, got %+v", body)
			}
			_, _ = w.Write([]byte(`{"id":"lead_1","title":"CRO"}`))
		})

		lead, err := c.UpdateLead(context.Background(), "lead_1", &UpdateLeadRequest{
			Title: "CRO",
		})
		if err != nil {
			t.Fatalf("UpdateLead() error = %v", err)
		}
		if lead.Title != "CRO" {
			t.Fatalf("unexpected lead: %+v", lead)
		}
	})

	t.Run("AddLeadContactChannels", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPost || r.URL.Path != "/leads/lead_1/contact-channels" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			emails, ok := body["emails"].([]any)
			if !ok || len(emails) != 1 || emails[0] != "alt@acme.example" {
				t.Fatalf("unexpected emails payload: %+v", body)
			}
			phones, ok := body["phones"].([]any)
			if !ok || len(phones) != 1 || phones[0] != "+14155550199" {
				t.Fatalf("unexpected phones payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{"lead":{"id":"lead_1","email":"alt@acme.example"}}`))
		})

		resp, err := c.AddLeadContactChannels(context.Background(), "lead_1", &ContactChannelsRequest{
			Emails: []string{"alt@acme.example"},
			Phones: []string{"+14155550199"},
		})
		if err != nil {
			t.Fatalf("AddLeadContactChannels() error = %v", err)
		}
		if resp.Lead == nil || resp.Lead.ID != "lead_1" {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})

	t.Run("QueryLeads", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPost || r.URL.Path != "/leads/query" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body["search"] != "alex@acme.example" {
				t.Fatalf("unexpected search: %+v", body)
			}
			_, _ = w.Write([]byte(`{"leads":[{"id":"lead_1","email":"alex@acme.example"}],"has_more":false}`))
		})

		resp, err := c.QueryLeads(context.Background(), &QueryLeadsRequest{
			Search: "alex@acme.example",
			Limit:  10,
		})
		if err != nil {
			t.Fatalf("QueryLeads() error = %v", err)
		}
		if len(resp.Leads) != 1 || resp.Leads[0].ID != "lead_1" {
			t.Fatalf("unexpected QueryLeads response: %+v", resp)
		}
	})

	t.Run("DeleteLeadsCanonicalSelection", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPost || r.URL.Path != "/leads/delete" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			sel, ok := body["selection"].(map[string]any)
			if !ok {
				t.Fatalf("missing canonical selection envelope: %+v", body)
			}
			if sel["mode"] != "ids" {
				t.Fatalf("selection.mode = %v, want ids", sel["mode"])
			}
			ids, ok := sel["ids"].([]any)
			if !ok || len(ids) != 2 || ids[0] != "lead_1" || ids[1] != "lead_2" {
				t.Fatalf("selection.ids = %+v, want [lead_1 lead_2]", sel["ids"])
			}
			_, _ = w.Write([]byte(`{"success":true,"deleted_count":2}`))
		})

		resp, err := c.DeleteLeads(context.Background(), []string{"lead_1", "lead_2"})
		if err != nil {
			t.Fatalf("DeleteLeads() error = %v", err)
		}
		if !resp.Success || resp.DeletedCount == nil || *resp.DeletedCount != 2 {
			t.Fatalf("unexpected DeleteLeads response: %+v", resp)
		}
	})
}

func TestCompanyEndpoints(t *testing.T) {
	t.Run("CreateCompanyStringEmployeeCount", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPost || r.URL.Path != "/companies/" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			empCount, ok := body["employee_count"].(string)
			if !ok || empCount != "51-200" {
				t.Fatalf("employee_count must be serialized as string, got %T (%v)", body["employee_count"], body["employee_count"])
			}
			w.WriteHeader(http.StatusCreated)
			// Verify FlexString accepts numeric employee_count on response as well as string.
			_, _ = w.Write([]byte(`{"_id":"comp_1","name":"Acme Corp","domain":"acme.example","employee_count":"51-200"}`))
		})

		comp, err := c.CreateCompany(context.Background(), &CreateCompanyRequest{
			Name:          "Acme Corp",
			Domain:        "acme.example",
			EmployeeCount: "51-200",
		})
		if err != nil {
			t.Fatalf("CreateCompany() error = %v", err)
		}
		if comp.ID != "comp_1" || string(comp.EmployeeCount) != "51-200" {
			t.Fatalf("unexpected company: %+v", comp)
		}
	})

	t.Run("GetCompanyNumericEmployeeCount", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodGet || r.URL.Path != "/companies/comp_1" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"Acme Corp","domain":"acme.example","employee_count":150}`))
		})

		comp, err := c.GetCompany(context.Background(), "comp_1")
		if err != nil {
			t.Fatalf("GetCompany() error = %v", err)
		}
		if string(comp.EmployeeCount) != "150" {
			t.Fatalf("EmployeeCount = %q, want %q", comp.EmployeeCount, "150")
		}
	})

	t.Run("UpdateCompanyOmitsDomain", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPatch || r.URL.Path != "/companies/comp_1" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if _, exists := body["domain"]; exists {
				t.Fatalf("PATCH /companies/{id} must omit domain, got payload: %+v", body)
			}
			if empCount, ok := body["employee_count"].(string); !ok || empCount != "201-500" {
				t.Fatalf("employee_count must be string, got %T (%v)", body["employee_count"], body["employee_count"])
			}
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"Acme Corp Updated","domain":"acme.example","employee_count":"201-500"}`))
		})

		comp, err := c.UpdateCompany(context.Background(), "comp_1", &UpdateCompanyRequest{
			Name:          "Acme Corp Updated",
			EmployeeCount: "201-500",
		})
		if err != nil {
			t.Fatalf("UpdateCompany() error = %v", err)
		}
		if comp.Name != "Acme Corp Updated" || string(comp.EmployeeCount) != "201-500" {
			t.Fatalf("unexpected company: %+v", comp)
		}
	})

	t.Run("QueryCompanies", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPost || r.URL.Path != "/companies/query" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			_, _ = w.Write([]byte(`{"companies":[{"id":"comp_1","name":"Acme Corp"}],"has_more":false}`))
		})

		resp, err := c.QueryCompanies(context.Background(), &QueryCompaniesRequest{
			Search: "Acme",
			Limit:  10,
		})
		if err != nil {
			t.Fatalf("QueryCompanies() error = %v", err)
		}
		if len(resp.Companies) != 1 || resp.Companies[0].ID != "comp_1" {
			t.Fatalf("unexpected QueryCompanies response: %+v", resp)
		}
	})

	t.Run("DeleteCompaniesCanonicalSelection", func(t *testing.T) {
		c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			assertStandardHeaders(t, r)
			if r.Method != http.MethodPost || r.URL.Path != "/companies/delete" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			sel, ok := body["selection"].(map[string]any)
			if !ok {
				t.Fatalf("missing canonical selection envelope: %+v", body)
			}
			if sel["mode"] != "ids" {
				t.Fatalf("selection.mode = %v, want ids", sel["mode"])
			}
			ids, ok := sel["ids"].([]any)
			if !ok || len(ids) != 1 || ids[0] != "comp_1" {
				t.Fatalf("selection.ids = %+v, want [comp_1]", sel["ids"])
			}
			_, _ = w.Write([]byte(`{"success":true,"deleted_count":1}`))
		})

		resp, err := c.DeleteCompanies(context.Background(), []string{"comp_1"})
		if err != nil {
			t.Fatalf("DeleteCompanies() error = %v", err)
		}
		if !resp.Success {
			t.Fatalf("unexpected DeleteCompanies response: %+v", resp)
		}
	})
}

func TestAPIErrorHandling(t *testing.T) {
	c, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/leads/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"detail":"Lead not found"}`))
		case "/auth/check":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"Invalid API key"}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`internal error`))
		}
	})

	_, err := c.GetLead(context.Background(), "missing")
	if !IsNotFound(err) {
		t.Fatalf("expected IsNotFound(err) == true, got %v", err)
	}
	if !strings.Contains(err.Error(), "Lead not found") {
		t.Fatalf("expected error message to include detail, got %q", err.Error())
	}

	_, err = c.AuthCheck(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 APIError, got %v", err)
	}
	if apiErr.Message != "Invalid API key" {
		t.Fatalf("APIError.Message = %q, want %q", apiErr.Message, "Invalid API key")
	}
}
