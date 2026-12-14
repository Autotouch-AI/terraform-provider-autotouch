package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func mustDynamicValue(t *testing.T, typ tftypes.Type, val any) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, val))
	if err != nil {
		t.Fatalf("NewDynamicValue() error = %v", err)
	}
	return &dv
}

func mustUnmarshalDynamicValue(t *testing.T, typ tftypes.Type, dv *tfprotov6.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	if dv == nil {
		t.Fatal("DynamicValue is nil")
	}
	raw, err := dv.Unmarshal(typ)
	if err != nil {
		t.Fatalf("DynamicValue.Unmarshal() error = %v", err)
	}
	var out map[string]tftypes.Value
	if err := raw.As(&out); err != nil {
		t.Fatalf("Value.As(map) error = %v", err)
	}
	return out
}

func assertNoDiagErrors(t *testing.T, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("unexpected diagnostic error: %s — %s", d.Summary, d.Detail)
		}
	}
}

func providerConfigType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"api_key":  tftypes.String,
			"base_url": tftypes.String,
		},
	}
}

func leadObjectType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":             tftypes.String,
			"email":          tftypes.String,
			"first_name":     tftypes.String,
			"last_name":      tftypes.String,
			"full_name":      tftypes.String,
			"title":          tftypes.String,
			"company_name":   tftypes.String,
			"company_domain": tftypes.String,
			"company_id":     tftypes.String,
			"linkedin_url":   tftypes.String,
			"phone_number":   tftypes.String,
			"city":           tftypes.String,
			"state":          tftypes.String,
			"country":        tftypes.String,
			"location":       tftypes.String,
			"lead_status":    tftypes.String,
			"notes":          tftypes.String,
			"created_at":     tftypes.String,
			"updated_at":     tftypes.String,
		},
	}
}

func companyObjectType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":             tftypes.String,
			"name":           tftypes.String,
			"domain":         tftypes.String,
			"industry":       tftypes.String,
			"employee_count": tftypes.String,
			"phone":          tftypes.String,
			"linkedin_url":   tftypes.String,
			"location":       tftypes.String,
			"city":           tftypes.String,
			"state":          tftypes.String,
			"country":        tftypes.String,
			"zip_code":       tftypes.String,
			"timezone":       tftypes.String,
			"created_at":     tftypes.String,
			"updated_at":     tftypes.String,
		},
	}
}

func authCheckObjectType() tftypes.Object {
	return tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"id":                   tftypes.String,
			"ok":                   tftypes.Bool,
			"auth_type":            tftypes.String,
			"user_id":              tftypes.String,
			"email":                tftypes.String,
			"organization_id":      tftypes.String,
			"api_key_id":           tftypes.String,
			"api_key_name":         tftypes.String,
			"granted_scopes":       tftypes.List{ElementType: tftypes.String},
			"missing_sales_scopes": tftypes.List{ElementType: tftypes.String},
		},
	}
}

func TestProviderSchemaAndConfiguration(t *testing.T) {
	ctx := context.Background()
	srv := providerserver.NewProtocol6(New("0.1.0-test")())()

	schemaResp, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema() error = %v", err)
	}
	assertNoDiagErrors(t, schemaResp.Diagnostics)

	if _, ok := schemaResp.ResourceSchemas["autotouch_lead"]; !ok {
		t.Fatal("missing resource schema autotouch_lead")
	}
	if _, ok := schemaResp.ResourceSchemas["autotouch_company"]; !ok {
		t.Fatal("missing resource schema autotouch_company")
	}
	if _, ok := schemaResp.DataSourceSchemas["autotouch_auth_check"]; !ok {
		t.Fatal("missing data source schema autotouch_auth_check")
	}

	// Missing API key must return an error diagnostic.
	t.Setenv(envAPIKey, "")
	t.Setenv(envBaseURL, "")
	cfgResp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: mustDynamicValue(t, providerConfigType(), map[string]tftypes.Value{
			"api_key":  tftypes.NewValue(tftypes.String, nil),
			"base_url": tftypes.NewValue(tftypes.String, nil),
		}),
	})
	if err != nil {
		t.Fatalf("ConfigureProvider() error = %v", err)
	}
	if len(cfgResp.Diagnostics) == 0 || cfgResp.Diagnostics[0].Severity != tfprotov6.DiagnosticSeverityError {
		t.Fatalf("expected error diagnostic for missing api_key, got %+v", cfgResp.Diagnostics)
	}

	// Env var fallback must succeed.
	t.Setenv(envAPIKey, "env-key-secret")
	t.Setenv(envBaseURL, "https://example.autotouch.test/api")
	cfgResp, err = srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: mustDynamicValue(t, providerConfigType(), map[string]tftypes.Value{
			"api_key":  tftypes.NewValue(tftypes.String, nil),
			"base_url": tftypes.NewValue(tftypes.String, nil),
		}),
	})
	if err != nil {
		t.Fatalf("ConfigureProvider(env) error = %v", err)
	}
	assertNoDiagErrors(t, cfgResp.Diagnostics)
}

func TestAuthCheckDataSource(t *testing.T) {
	ctx := context.Background()
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != "/auth/check" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"ok": true,
			"auth_type": "api_key",
			"user_id": "user_42",
			"email": "ops@acme.example",
			"organization_id": "org_99",
			"api_key_id": "key_77",
			"api_key_name": "Terraform",
			"granted_scopes": ["leads:read", "leads:write", "companies:write"],
			"missing_sales_scopes": []
		}`))
	}))
	defer apiServer.Close()

	srv := providerserver.NewProtocol6(New("0.1.0-test")())()
	cfgResp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: mustDynamicValue(t, providerConfigType(), map[string]tftypes.Value{
			"api_key":  tftypes.NewValue(tftypes.String, "test-token"),
			"base_url": tftypes.NewValue(tftypes.String, apiServer.URL),
		}),
	})
	if err != nil {
		t.Fatalf("ConfigureProvider() error = %v", err)
	}
	assertNoDiagErrors(t, cfgResp.Diagnostics)

	readResp, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{
		TypeName: "autotouch_auth_check",
		Config: mustDynamicValue(t, authCheckObjectType(), map[string]tftypes.Value{
			"id":                   tftypes.NewValue(tftypes.String, nil),
			"ok":                   tftypes.NewValue(tftypes.Bool, nil),
			"auth_type":            tftypes.NewValue(tftypes.String, nil),
			"user_id":              tftypes.NewValue(tftypes.String, nil),
			"email":                tftypes.NewValue(tftypes.String, nil),
			"organization_id":      tftypes.NewValue(tftypes.String, nil),
			"api_key_id":           tftypes.NewValue(tftypes.String, nil),
			"api_key_name":         tftypes.NewValue(tftypes.String, nil),
			"granted_scopes":       tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
			"missing_sales_scopes": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
		}),
	})
	if err != nil {
		t.Fatalf("ReadDataSource() error = %v", err)
	}
	assertNoDiagErrors(t, readResp.Diagnostics)

	state := mustUnmarshalDynamicValue(t, authCheckObjectType(), readResp.State)
	var okVal bool
	_ = state["ok"].As(&okVal)
	var orgID, keyID string
	_ = state["organization_id"].As(&orgID)
	_ = state["api_key_id"].As(&keyID)

	if !okVal || orgID != "org_99" || keyID != "key_77" {
		t.Fatalf("unexpected auth_check state: ok=%v org=%q key=%q", okVal, orgID, keyID)
	}
}

func TestLeadResourceCRUDAndImport(t *testing.T) {
	ctx := context.Background()

	var (
		mu              sync.Mutex
		leads           = map[string]map[string]any{}
		putCalled       bool
		channelsCalled  bool
		deleteCalled    bool
		lastDeleteBody  map[string]any
		lastPutBody     map[string]any
		lastChannelBody map[string]any
	)

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/leads/":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			record := map[string]any{
				"id":             "lead_100",
				"email":          body["email"],
				"first_name":     body["first_name"],
				"last_name":      body["last_name"],
				"full_name":      "Alex Rivera",
				"title":          body["title"],
				"company_name":   body["company_name"],
				"company_domain": body["company_domain"],
				"company_id":     "comp_1",
				"phone_number":   body["phone_number"],
				"created_at":     "2026-01-01T00:00:00Z",
				"updated_at":     "2026-01-01T00:00:00Z",
			}
			leads["lead_100"] = record
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(record)

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/leads/"):
			id := strings.TrimPrefix(r.URL.Path, "/leads/")
			record, ok := leads[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"detail":"Lead not found"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(record)

		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/leads/"):
			id := strings.TrimPrefix(r.URL.Path, "/leads/")
			record, ok := leads[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			putCalled = true
			lastPutBody = body
			for k, v := range body {
				record[k] = v
			}
			record["updated_at"] = "2026-01-02T00:00:00Z"
			_ = json.NewEncoder(w).Encode(record)

		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/contact-channels"):
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/leads/"), "/contact-channels")
			record, ok := leads[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			channelsCalled = true
			lastChannelBody = body
			if emails, ok := body["emails"].([]any); ok && len(emails) > 0 {
				record["email"] = emails[0]
			}
			if phones, ok := body["phones"].([]any); ok && len(phones) > 0 {
				record["phone_number"] = phones[0]
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"lead": record})

		case r.Method == http.MethodPost && r.URL.Path == "/leads/delete":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			deleteCalled = true
			lastDeleteBody = body
			if sel, ok := body["selection"].(map[string]any); ok {
				if ids, ok := sel["ids"].([]any); ok {
					for _, rawID := range ids {
						if id, ok := rawID.(string); ok {
							delete(leads, id)
						}
					}
				}
			}
			_, _ = w.Write([]byte(`{"success":true,"deleted_count":1}`))

		default:
			t.Errorf("unexpected endpoint: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer apiServer.Close()

	srv := providerserver.NewProtocol6(New("0.1.0-test")())()
	cfgResp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: mustDynamicValue(t, providerConfigType(), map[string]tftypes.Value{
			"api_key":  tftypes.NewValue(tftypes.String, "test-token"),
			"base_url": tftypes.NewValue(tftypes.String, apiServer.URL),
		}),
	})
	if err != nil {
		t.Fatalf("ConfigureProvider() error = %v", err)
	}
	assertNoDiagErrors(t, cfgResp.Diagnostics)

	leadType := leadObjectType()
	nullLead := mustDynamicValue(t, leadType, nil)

	// 1. CREATE
	createPlan := mustDynamicValue(t, leadType, map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"email":          tftypes.NewValue(tftypes.String, "alex@acme.example"),
		"first_name":     tftypes.NewValue(tftypes.String, "Alex"),
		"last_name":      tftypes.NewValue(tftypes.String, "Rivera"),
		"full_name":      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"title":          tftypes.NewValue(tftypes.String, "VP Sales"),
		"company_name":   tftypes.NewValue(tftypes.String, "Acme Corp"),
		"company_domain": tftypes.NewValue(tftypes.String, "acme.example"),
		"company_id":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"linkedin_url":   tftypes.NewValue(tftypes.String, nil),
		"phone_number":   tftypes.NewValue(tftypes.String, "+14155550100"),
		"city":           tftypes.NewValue(tftypes.String, nil),
		"state":          tftypes.NewValue(tftypes.String, nil),
		"country":        tftypes.NewValue(tftypes.String, nil),
		"location":       tftypes.NewValue(tftypes.String, nil),
		"lead_status":    tftypes.NewValue(tftypes.String, nil),
		"notes":          tftypes.NewValue(tftypes.String, nil),
		"created_at":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"updated_at":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	createResp, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "autotouch_lead",
		PriorState:   nullLead,
		PlannedState: createPlan,
		Config:       createPlan,
	})
	if err != nil {
		t.Fatalf("Create ApplyResourceChange() error = %v", err)
	}
	assertNoDiagErrors(t, createResp.Diagnostics)

	createdState := mustUnmarshalDynamicValue(t, leadType, createResp.NewState)
	var id string
	_ = createdState["id"].As(&id)
	if id != "lead_100" {
		t.Fatalf("created lead id = %q, want lead_100", id)
	}

	// 2. READ
	readResp, err := srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName:     "autotouch_lead",
		CurrentState: createResp.NewState,
	})
	if err != nil {
		t.Fatalf("ReadResource() error = %v", err)
	}
	assertNoDiagErrors(t, readResp.Diagnostics)

	// 3. UPDATE (scalar title + new email -> PUT must omit email, contact-channels must merge email)
	updatePlan := mustDynamicValue(t, leadType, map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, "lead_100"),
		"email":          tftypes.NewValue(tftypes.String, "alex.rivera@acme.example"),
		"first_name":     tftypes.NewValue(tftypes.String, "Alex"),
		"last_name":      tftypes.NewValue(tftypes.String, "Rivera"),
		"full_name":      tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"title":          tftypes.NewValue(tftypes.String, "Chief Revenue Officer"),
		"company_name":   tftypes.NewValue(tftypes.String, "Acme Corp"),
		"company_domain": tftypes.NewValue(tftypes.String, "acme.example"),
		"company_id":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"linkedin_url":   tftypes.NewValue(tftypes.String, nil),
		"phone_number":   tftypes.NewValue(tftypes.String, "+14155550100"),
		"city":           tftypes.NewValue(tftypes.String, nil),
		"state":          tftypes.NewValue(tftypes.String, nil),
		"country":        tftypes.NewValue(tftypes.String, nil),
		"location":       tftypes.NewValue(tftypes.String, nil),
		"lead_status":    tftypes.NewValue(tftypes.String, nil),
		"notes":          tftypes.NewValue(tftypes.String, nil),
		"created_at":     tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
		"updated_at":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	updateResp, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "autotouch_lead",
		PriorState:   readResp.NewState,
		PlannedState: updatePlan,
		Config:       updatePlan,
	})
	if err != nil {
		t.Fatalf("Update ApplyResourceChange() error = %v", err)
	}
	assertNoDiagErrors(t, updateResp.Diagnostics)

	mu.Lock()
	if !putCalled {
		t.Fatal("expected PUT /leads/{id} to be called")
	}
	if _, hasEmail := lastPutBody["email"]; hasEmail {
		t.Fatalf("PUT /leads/{id} must NEVER send email, got %+v", lastPutBody)
	}
	if _, hasPhone := lastPutBody["phone_number"]; hasPhone {
		t.Fatalf("PUT /leads/{id} must NEVER send phone_number, got %+v", lastPutBody)
	}
	if !channelsCalled {
		t.Fatal("expected POST /leads/{id}/contact-channels to be called when email changed")
	}
	if emails, ok := lastChannelBody["emails"].([]any); !ok || len(emails) != 1 || emails[0] != "alex.rivera@acme.example" {
		t.Fatalf("unexpected contact-channels payload: %+v", lastChannelBody)
	}
	mu.Unlock()

	// 4. IMPORT
	importResp, err := srv.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{
		TypeName: "autotouch_lead",
		ID:       "lead_100",
	})
	if err != nil {
		t.Fatalf("ImportResourceState() error = %v", err)
	}
	assertNoDiagErrors(t, importResp.Diagnostics)
	if len(importResp.ImportedResources) != 1 {
		t.Fatalf("expected 1 imported resource, got %d", len(importResp.ImportedResources))
	}

	// 5. DELETE
	deleteResp, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "autotouch_lead",
		PriorState:   updateResp.NewState,
		PlannedState: nullLead,
		Config:       nullLead,
	})
	if err != nil {
		t.Fatalf("Delete ApplyResourceChange() error = %v", err)
	}
	assertNoDiagErrors(t, deleteResp.Diagnostics)

	mu.Lock()
	if !deleteCalled {
		t.Fatal("expected POST /leads/delete to be called")
	}
	sel, ok := lastDeleteBody["selection"].(map[string]any)
	if !ok || sel["mode"] != "ids" {
		t.Fatalf("delete payload missing canonical selection.mode=ids: %+v", lastDeleteBody)
	}
	mu.Unlock()

	// 6. READ AFTER DELETE (404 removes resource from state cleanly)
	driftResp, err := srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName:     "autotouch_lead",
		CurrentState: updateResp.NewState,
	})
	if err != nil {
		t.Fatalf("ReadResource(404) error = %v", err)
	}
	assertNoDiagErrors(t, driftResp.Diagnostics)
	rawAfter404, err := driftResp.NewState.Unmarshal(leadType)
	if err != nil {
		t.Fatalf("unmarshal 404 state error = %v", err)
	}
	if !rawAfter404.IsNull() {
		t.Fatalf("expected null state after 404 drift, got %+v", rawAfter404)
	}
}

func TestCompanyResourceCRUDReplaceAndImport(t *testing.T) {
	ctx := context.Background()

	var (
		mu             sync.Mutex
		companies      = map[string]map[string]any{}
		lastCreateBody map[string]any
		lastPatchBody  map[string]any
		lastDeleteBody map[string]any
		patchCalled    bool
		deleteCalled   bool
	)

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/companies/":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			lastCreateBody = body
			record := map[string]any{
				"id":             "comp_200",
				"name":           body["name"],
				"domain":         body["domain"],
				"industry":       body["industry"],
				"employee_count": body["employee_count"],
				"created_at":     "2026-01-01T00:00:00Z",
				"updated_at":     "2026-01-01T00:00:00Z",
			}
			companies["comp_200"] = record
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(record)

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/companies/"):
			id := strings.TrimPrefix(r.URL.Path, "/companies/")
			record, ok := companies[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"detail":"Company not found"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(record)

		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/companies/"):
			id := strings.TrimPrefix(r.URL.Path, "/companies/")
			record, ok := companies[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			patchCalled = true
			lastPatchBody = body
			for k, v := range body {
				record[k] = v
			}
			record["updated_at"] = "2026-01-03T00:00:00Z"
			_ = json.NewEncoder(w).Encode(record)

		case r.Method == http.MethodPost && r.URL.Path == "/companies/delete":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			deleteCalled = true
			lastDeleteBody = body
			if sel, ok := body["selection"].(map[string]any); ok {
				if ids, ok := sel["ids"].([]any); ok {
					for _, rawID := range ids {
						if id, ok := rawID.(string); ok {
							delete(companies, id)
						}
					}
				}
			}
			_, _ = w.Write([]byte(`{"success":true,"deleted_count":1}`))

		default:
			t.Errorf("unexpected endpoint: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer apiServer.Close()

	srv := providerserver.NewProtocol6(New("0.1.0-test")())()
	cfgResp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: mustDynamicValue(t, providerConfigType(), map[string]tftypes.Value{
			"api_key":  tftypes.NewValue(tftypes.String, "test-token"),
			"base_url": tftypes.NewValue(tftypes.String, apiServer.URL),
		}),
	})
	if err != nil {
		t.Fatalf("ConfigureProvider() error = %v", err)
	}
	assertNoDiagErrors(t, cfgResp.Diagnostics)

	compType := companyObjectType()
	nullComp := mustDynamicValue(t, compType, nil)

	// 1. CREATE (verify employee_count serialized as string)
	createPlan := mustDynamicValue(t, compType, map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"name":           tftypes.NewValue(tftypes.String, "Acme Corp"),
		"domain":         tftypes.NewValue(tftypes.String, "acme.example"),
		"industry":       tftypes.NewValue(tftypes.String, "B2B SaaS"),
		"employee_count": tftypes.NewValue(tftypes.String, "51-200"),
		"phone":          tftypes.NewValue(tftypes.String, nil),
		"linkedin_url":   tftypes.NewValue(tftypes.String, nil),
		"location":       tftypes.NewValue(tftypes.String, nil),
		"city":           tftypes.NewValue(tftypes.String, nil),
		"state":          tftypes.NewValue(tftypes.String, nil),
		"country":        tftypes.NewValue(tftypes.String, nil),
		"zip_code":       tftypes.NewValue(tftypes.String, nil),
		"timezone":       tftypes.NewValue(tftypes.String, nil),
		"created_at":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"updated_at":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	createResp, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "autotouch_company",
		PriorState:   nullComp,
		PlannedState: createPlan,
		Config:       createPlan,
	})
	if err != nil {
		t.Fatalf("Create company error = %v", err)
	}
	assertNoDiagErrors(t, createResp.Diagnostics)

	mu.Lock()
	if emp, ok := lastCreateBody["employee_count"].(string); !ok || emp != "51-200" {
		t.Fatalf("employee_count must be string, got %T (%v)", lastCreateBody["employee_count"], lastCreateBody["employee_count"])
	}
	mu.Unlock()

	// 2. PLAN domain change -> must trigger RequiresReplace on domain
	domainChangeProposed := mustDynamicValue(t, compType, map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, "comp_200"),
		"name":           tftypes.NewValue(tftypes.String, "Acme Corp"),
		"domain":         tftypes.NewValue(tftypes.String, "newacme.example"),
		"industry":       tftypes.NewValue(tftypes.String, "B2B SaaS"),
		"employee_count": tftypes.NewValue(tftypes.String, "51-200"),
		"phone":          tftypes.NewValue(tftypes.String, nil),
		"linkedin_url":   tftypes.NewValue(tftypes.String, nil),
		"location":       tftypes.NewValue(tftypes.String, nil),
		"city":           tftypes.NewValue(tftypes.String, nil),
		"state":          tftypes.NewValue(tftypes.String, nil),
		"country":        tftypes.NewValue(tftypes.String, nil),
		"zip_code":       tftypes.NewValue(tftypes.String, nil),
		"timezone":       tftypes.NewValue(tftypes.String, nil),
		"created_at":     tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
		"updated_at":     tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
	})
	planResp, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "autotouch_company",
		PriorState:       createResp.NewState,
		ProposedNewState: domainChangeProposed,
		Config:           domainChangeProposed,
	})
	if err != nil {
		t.Fatalf("PlanResourceChange() error = %v", err)
	}
	assertNoDiagErrors(t, planResp.Diagnostics)
	if len(planResp.RequiresReplace) == 0 {
		t.Fatal("expected changing company domain to require replacement")
	}

	// 3. UPDATE mutable fields -> PATCH must omit domain
	updatePlan := mustDynamicValue(t, compType, map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, "comp_200"),
		"name":           tftypes.NewValue(tftypes.String, "Acme Corporation"),
		"domain":         tftypes.NewValue(tftypes.String, "acme.example"),
		"industry":       tftypes.NewValue(tftypes.String, "Enterprise Software"),
		"employee_count": tftypes.NewValue(tftypes.String, "201-500"),
		"phone":          tftypes.NewValue(tftypes.String, nil),
		"linkedin_url":   tftypes.NewValue(tftypes.String, nil),
		"location":       tftypes.NewValue(tftypes.String, nil),
		"city":           tftypes.NewValue(tftypes.String, nil),
		"state":          tftypes.NewValue(tftypes.String, nil),
		"country":        tftypes.NewValue(tftypes.String, nil),
		"zip_code":       tftypes.NewValue(tftypes.String, nil),
		"timezone":       tftypes.NewValue(tftypes.String, nil),
		"created_at":     tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
		"updated_at":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	updateResp, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "autotouch_company",
		PriorState:   createResp.NewState,
		PlannedState: updatePlan,
		Config:       updatePlan,
	})
	if err != nil {
		t.Fatalf("Update company error = %v", err)
	}
	assertNoDiagErrors(t, updateResp.Diagnostics)

	mu.Lock()
	if !patchCalled {
		t.Fatal("expected PATCH /companies/{id} to be called")
	}
	if _, hasDomain := lastPatchBody["domain"]; hasDomain {
		t.Fatalf("PATCH /companies/{id} must omit domain, got %+v", lastPatchBody)
	}
	mu.Unlock()

	// 4. IMPORT
	importResp, err := srv.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{
		TypeName: "autotouch_company",
		ID:       "comp_200",
	})
	if err != nil {
		t.Fatalf("ImportResourceState() error = %v", err)
	}
	assertNoDiagErrors(t, importResp.Diagnostics)
	if len(importResp.ImportedResources) != 1 {
		t.Fatalf("expected 1 imported company, got %d", len(importResp.ImportedResources))
	}

	// 5. DELETE
	deleteResp, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "autotouch_company",
		PriorState:   updateResp.NewState,
		PlannedState: nullComp,
		Config:       nullComp,
	})
	if err != nil {
		t.Fatalf("Delete company error = %v", err)
	}
	assertNoDiagErrors(t, deleteResp.Diagnostics)

	mu.Lock()
	if !deleteCalled {
		t.Fatal("expected POST /companies/delete to be called")
	}
	sel, ok := lastDeleteBody["selection"].(map[string]any)
	if !ok || sel["mode"] != "ids" {
		t.Fatalf("delete payload missing canonical selection.mode=ids: %+v", lastDeleteBody)
	}
	mu.Unlock()
}
