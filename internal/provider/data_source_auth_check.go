package provider

import (
	"context"
	"fmt"

	"github.com/Autotouch-AI/terraform-provider-autotouch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure AuthCheckDataSource satisfies framework interfaces.
var (
	_ datasource.DataSource              = &AuthCheckDataSource{}
	_ datasource.DataSourceWithConfigure = &AuthCheckDataSource{}
)

// AuthCheckDataSource verifies the configured API key via GET /auth/check.
type AuthCheckDataSource struct {
	client *client.Client
}

// AuthCheckDataSourceModel maps the autotouch_auth_check schema to Go types.
type AuthCheckDataSourceModel struct {
	ID                 types.String `tfsdk:"id"`
	OK                 types.Bool   `tfsdk:"ok"`
	AuthType           types.String `tfsdk:"auth_type"`
	UserID             types.String `tfsdk:"user_id"`
	Email              types.String `tfsdk:"email"`
	OrganizationID     types.String `tfsdk:"organization_id"`
	APIKeyID           types.String `tfsdk:"api_key_id"`
	APIKeyName         types.String `tfsdk:"api_key_name"`
	GrantedScopes      types.List   `tfsdk:"granted_scopes"`
	MissingSalesScopes types.List   `tfsdk:"missing_sales_scopes"`
}

// NewAuthCheckDataSource returns a new autotouch_auth_check data source instance.
func NewAuthCheckDataSource() datasource.DataSource {
	return &AuthCheckDataSource{}
}

// Metadata sets the data source type name.
func (d *AuthCheckDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_auth_check"
}

// Schema defines the autotouch_auth_check Terraform schema.
func (d *AuthCheckDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Verifies the configured Autotouch Developer API Key via `GET /auth/check` and exposes the authenticated user, organization, and granted scopes.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier for this data source reading (defaults to `api_key_id`, falling back to `user_id` or `auth_check`).",
				Computed:            true,
			},
			"ok": schema.BoolAttribute{
				MarkdownDescription: "Whether authentication succeeded.",
				Computed:            true,
			},
			"auth_type": schema.StringAttribute{
				MarkdownDescription: "Authentication type reported by the API (for example, `api_key`).",
				Computed:            true,
			},
			"user_id": schema.StringAttribute{
				MarkdownDescription: "Authenticated Autotouch user identifier.",
				Computed:            true,
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "Email address of the authenticated user.",
				Computed:            true,
			},
			"organization_id": schema.StringAttribute{
				MarkdownDescription: "Organization identifier associated with the API key.",
				Computed:            true,
			},
			"api_key_id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the Developer API Key.",
				Computed:            true,
			},
			"api_key_name": schema.StringAttribute{
				MarkdownDescription: "Display name of the Developer API Key.",
				Computed:            true,
			},
			"granted_scopes": schema.ListAttribute{
				MarkdownDescription: "Scopes granted to the configured API key.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"missing_sales_scopes": schema.ListAttribute{
				MarkdownDescription: "Sales scopes not granted to the configured API key.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

// Configure attaches the configured Autotouch API client to the data source.
func (d *AuthCheckDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider maintainers.", req.ProviderData),
		)
		return
	}
	d.client = apiClient
}

// Read executes GET /auth/check and populates the data source state.
func (d *AuthCheckDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	check, err := d.client.AuthCheck(ctx)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Checking Autotouch Authentication",
			fmt.Sprintf("Could not verify Autotouch API key via GET /auth/check: %s", err.Error()),
		)
		return
	}

	granted := check.GrantedScopes
	if granted == nil {
		granted = []string{}
	}
	grantedList, diags := types.ListValueFrom(ctx, types.StringType, granted)
	resp.Diagnostics.Append(diags...)

	missing := check.MissingSalesScopes
	if missing == nil {
		missing = []string{}
	}
	missingList, diags := types.ListValueFrom(ctx, types.StringType, missing)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := check.APIKeyID
	if id == "" {
		id = check.UserID
	}
	if id == "" {
		id = "auth_check"
	}

	state := AuthCheckDataSourceModel{
		ID:                 types.StringValue(id),
		OK:                 types.BoolValue(check.OK),
		AuthType:           types.StringValue(check.AuthType),
		UserID:             types.StringValue(check.UserID),
		Email:              types.StringValue(check.Email),
		OrganizationID:     types.StringValue(check.OrganizationID),
		APIKeyID:           types.StringValue(check.APIKeyID),
		APIKeyName:         types.StringValue(check.APIKeyName),
		GrantedScopes:      grantedList,
		MissingSalesScopes: missingList,
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
