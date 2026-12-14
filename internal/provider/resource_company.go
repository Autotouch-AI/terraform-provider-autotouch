package provider

import (
	"context"
	"fmt"

	"github.com/Autotouch-AI/terraform-provider-autotouch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure CompanyResource satisfies framework interfaces.
var (
	_ resource.Resource                = &CompanyResource{}
	_ resource.ResourceWithConfigure   = &CompanyResource{}
	_ resource.ResourceWithImportState = &CompanyResource{}
)

// CompanyResource manages a company in Autotouch AI.
type CompanyResource struct {
	client *client.Client
}

// CompanyResourceModel maps the autotouch_company schema to Go types.
type CompanyResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Domain        types.String `tfsdk:"domain"`
	Industry      types.String `tfsdk:"industry"`
	EmployeeCount types.String `tfsdk:"employee_count"`
	Phone         types.String `tfsdk:"phone"`
	LinkedInURL   types.String `tfsdk:"linkedin_url"`
	Location      types.String `tfsdk:"location"`
	City          types.String `tfsdk:"city"`
	State         types.String `tfsdk:"state"`
	Country       types.String `tfsdk:"country"`
	ZipCode       types.String `tfsdk:"zip_code"`
	Timezone      types.String `tfsdk:"timezone"`
	CreatedAt     types.String `tfsdk:"created_at"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
}

// NewCompanyResource returns a new autotouch_company resource instance.
func NewCompanyResource() resource.Resource {
	return &CompanyResource{}
}

// Metadata sets the resource type name.
func (r *CompanyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_company"
}

// Schema defines the autotouch_company Terraform schema.
func (r *CompanyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a company record in Autotouch AI. Company `domain` is immutable on update (changing it replaces the resource), and `employee_count` is serialized as a string.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier of the company.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the company.",
				Required:            true,
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "Primary website domain of the company (for example, `acme.example`). Immutable after creation; modifying this forces replacement.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"industry": schema.StringAttribute{
				MarkdownDescription: "Industry classification for the company.",
				Optional:            true,
			},
			"employee_count": schema.StringAttribute{
				MarkdownDescription: "Employee headcount or range as a string (for example, `51-200` or `120`).",
				Optional:            true,
			},
			"phone": schema.StringAttribute{
				MarkdownDescription: "Main phone number for the company.",
				Optional:            true,
			},
			"linkedin_url": schema.StringAttribute{
				MarkdownDescription: "LinkedIn company page URL.",
				Optional:            true,
			},
			"location": schema.StringAttribute{
				MarkdownDescription: "Free-form headquarters location string.",
				Optional:            true,
			},
			"city": schema.StringAttribute{
				MarkdownDescription: "City where the company is headquartered.",
				Optional:            true,
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "State or region where the company is headquartered.",
				Optional:            true,
			},
			"country": schema.StringAttribute{
				MarkdownDescription: "Country where the company is headquartered.",
				Optional:            true,
			},
			"zip_code": schema.StringAttribute{
				MarkdownDescription: "Postal or ZIP code.",
				Optional:            true,
			},
			"timezone": schema.StringAttribute{
				MarkdownDescription: "IANA timezone identifier (for example, `America/New_York`).",
				Optional:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "ISO-8601 timestamp when the company was created.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "ISO-8601 timestamp when the company was last updated.",
				Computed:            true,
			},
		},
	}
}

// Configure attaches the configured Autotouch API client to the resource.
func (r *CompanyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	apiClient, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider maintainers.", req.ProviderData),
		)
		return
	}
	r.client = apiClient
}

// Create creates a new company via POST /companies/.
func (r *CompanyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CompanyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := &client.CreateCompanyRequest{
		Name:          plan.Name.ValueString(),
		Domain:        plan.Domain.ValueString(),
		Industry:      plan.Industry.ValueString(),
		EmployeeCount: plan.EmployeeCount.ValueString(),
		Phone:         plan.Phone.ValueString(),
		LinkedInURL:   plan.LinkedInURL.ValueString(),
		Location:      plan.Location.ValueString(),
		City:          plan.City.ValueString(),
		State:         plan.State.ValueString(),
		Country:       plan.Country.ValueString(),
		ZipCode:       plan.ZipCode.ValueString(),
		Timezone:      plan.Timezone.ValueString(),
	}

	created, err := r.client.CreateCompany(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Autotouch Company",
			fmt.Sprintf("Could not create company: %s", err.Error()),
		)
		return
	}

	state := mapCompanyToModel(created, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read refreshes the company state via GET /companies/{id}.
func (r *CompanyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CompanyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	company, err := r.client.GetCompany(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error Reading Autotouch Company",
			fmt.Sprintf("Could not read company ID %s: %s", state.ID.ValueString(), err.Error()),
		)
		return
	}

	updated := mapCompanyToModel(company, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}

// Update updates mutable fields on an existing company via PATCH /companies/{id}
// (omitting domain).
func (r *CompanyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior CompanyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	companyID := prior.ID.ValueString()

	updateReq := &client.UpdateCompanyRequest{
		Name:          plan.Name.ValueString(),
		Industry:      plan.Industry.ValueString(),
		EmployeeCount: plan.EmployeeCount.ValueString(),
		Phone:         plan.Phone.ValueString(),
		LinkedInURL:   plan.LinkedInURL.ValueString(),
		Location:      plan.Location.ValueString(),
		City:          plan.City.ValueString(),
		State:         plan.State.ValueString(),
		Country:       plan.Country.ValueString(),
		ZipCode:       plan.ZipCode.ValueString(),
		Timezone:      plan.Timezone.ValueString(),
	}

	updated, err := r.client.UpdateCompany(ctx, companyID, updateReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Autotouch Company",
			fmt.Sprintf("Could not update company ID %s: %s", companyID, err.Error()),
		)
		return
	}

	state := mapCompanyToModel(updated, plan)
	if state.ID.ValueString() == "" {
		state.ID = types.StringValue(companyID)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Delete removes the company via POST /companies/delete using canonical selection.mode="ids".
func (r *CompanyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CompanyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.DeleteCompanies(ctx, []string{state.ID.ValueString()}); err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			"Error Deleting Autotouch Company",
			fmt.Sprintf("Could not delete company ID %s: %s", state.ID.ValueString(), err.Error()),
		)
		return
	}
}

// ImportState imports an existing company by its Autotouch ID.
func (r *CompanyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func mapCompanyToModel(company *client.Company, ref CompanyResourceModel) CompanyResourceModel {
	if company == nil {
		return ref
	}

	id := company.ID
	if id == "" {
		id = ref.ID.ValueString()
	}

	name := company.Name
	if name == "" {
		name = ref.Name.ValueString()
	}

	return CompanyResourceModel{
		ID:            types.StringValue(id),
		Name:          types.StringValue(name),
		Domain:        optionalString(company.Domain, ref.Domain),
		Industry:      optionalString(company.Industry, ref.Industry),
		EmployeeCount: optionalString(string(company.EmployeeCount), ref.EmployeeCount),
		Phone:         optionalString(company.Phone, ref.Phone),
		LinkedInURL:   optionalString(company.LinkedInURL, ref.LinkedInURL),
		Location:      optionalString(company.Location, ref.Location),
		City:          optionalString(company.City, ref.City),
		State:         optionalString(company.State, ref.State),
		Country:       optionalString(company.Country, ref.Country),
		ZipCode:       optionalString(company.ZipCode, ref.ZipCode),
		Timezone:      optionalString(company.Timezone, ref.Timezone),
		CreatedAt:     types.StringValue(company.CreatedAt),
		UpdatedAt:     types.StringValue(company.UpdatedAt),
	}
}
