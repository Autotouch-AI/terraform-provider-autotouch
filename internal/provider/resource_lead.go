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

// Ensure LeadResource satisfies framework interfaces.
var (
	_ resource.Resource                = &LeadResource{}
	_ resource.ResourceWithConfigure   = &LeadResource{}
	_ resource.ResourceWithImportState = &LeadResource{}
)

// LeadResource manages a lead in Autotouch AI.
type LeadResource struct {
	client *client.Client
}

// LeadResourceModel maps the autotouch_lead schema to Go types.
type LeadResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Email         types.String `tfsdk:"email"`
	FirstName     types.String `tfsdk:"first_name"`
	LastName      types.String `tfsdk:"last_name"`
	FullName      types.String `tfsdk:"full_name"`
	Title         types.String `tfsdk:"title"`
	CompanyName   types.String `tfsdk:"company_name"`
	CompanyDomain types.String `tfsdk:"company_domain"`
	CompanyID     types.String `tfsdk:"company_id"`
	LinkedInURL   types.String `tfsdk:"linkedin_url"`
	PhoneNumber   types.String `tfsdk:"phone_number"`
	City          types.String `tfsdk:"city"`
	State         types.String `tfsdk:"state"`
	Country       types.String `tfsdk:"country"`
	Location      types.String `tfsdk:"location"`
	LeadStatus    types.String `tfsdk:"lead_status"`
	Notes         types.String `tfsdk:"notes"`
	CreatedAt     types.String `tfsdk:"created_at"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
}

// NewLeadResource returns a new autotouch_lead resource instance.
func NewLeadResource() resource.Resource {
	return &LeadResource{}
}

// Metadata sets the resource type name.
func (r *LeadResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lead"
}

// Schema defines the autotouch_lead Terraform schema.
func (r *LeadResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a lead record in Autotouch AI. Scalar profile updates are sent via `PUT /leads/{id}`, and new email or phone contact channels are merged via `POST /leads/{id}/contact-channels`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier of the lead.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "Primary email address of the lead. On update, changing this value merges the new email via `POST /leads/{id}/contact-channels`.",
				Optional:            true,
			},
			"first_name": schema.StringAttribute{
				MarkdownDescription: "First name of the lead.",
				Optional:            true,
			},
			"last_name": schema.StringAttribute{
				MarkdownDescription: "Last name of the lead.",
				Optional:            true,
			},
			"full_name": schema.StringAttribute{
				MarkdownDescription: "Full display name of the lead returned by Autotouch.",
				Computed:            true,
			},
			"title": schema.StringAttribute{
				MarkdownDescription: "Job title of the lead.",
				Optional:            true,
			},
			"company_name": schema.StringAttribute{
				MarkdownDescription: "Name of the company where the lead works.",
				Optional:            true,
			},
			"company_domain": schema.StringAttribute{
				MarkdownDescription: "Website domain of the lead's company (for example, `acme.example`).",
				Optional:            true,
			},
			"company_id": schema.StringAttribute{
				MarkdownDescription: "Associated company identifier in Autotouch, if linked.",
				Computed:            true,
			},
			"linkedin_url": schema.StringAttribute{
				MarkdownDescription: "LinkedIn profile URL for the lead.",
				Optional:            true,
			},
			"phone_number": schema.StringAttribute{
				MarkdownDescription: "Phone number for the lead. On update, changing this value merges the new number via `POST /leads/{id}/contact-channels`.",
				Optional:            true,
			},
			"city": schema.StringAttribute{
				MarkdownDescription: "City where the lead is located.",
				Optional:            true,
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "State or region where the lead is located.",
				Optional:            true,
			},
			"country": schema.StringAttribute{
				MarkdownDescription: "Country where the lead is located.",
				Optional:            true,
			},
			"location": schema.StringAttribute{
				MarkdownDescription: "Free-form location string for the lead.",
				Optional:            true,
			},
			"lead_status": schema.StringAttribute{
				MarkdownDescription: "Workflow status of the lead.",
				Optional:            true,
			},
			"notes": schema.StringAttribute{
				MarkdownDescription: "Notes attached to the lead.",
				Optional:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "ISO-8601 timestamp when the lead was created.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "ISO-8601 timestamp when the lead was last updated.",
				Computed:            true,
			},
		},
	}
}

// Configure attaches the configured Autotouch API client to the resource.
func (r *LeadResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Create creates a new Autotouch lead via POST /leads/.
func (r *LeadResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan LeadResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := &client.CreateLeadRequest{
		Email:         plan.Email.ValueString(),
		FirstName:     plan.FirstName.ValueString(),
		LastName:      plan.LastName.ValueString(),
		Title:         plan.Title.ValueString(),
		CompanyName:   plan.CompanyName.ValueString(),
		CompanyDomain: plan.CompanyDomain.ValueString(),
		LinkedInURL:   plan.LinkedInURL.ValueString(),
		PhoneNumber:   plan.PhoneNumber.ValueString(),
		City:          plan.City.ValueString(),
		State:         plan.State.ValueString(),
		Country:       plan.Country.ValueString(),
		Location:      plan.Location.ValueString(),
		LeadStatus:    plan.LeadStatus.ValueString(),
		Notes:         plan.Notes.ValueString(),
	}

	created, err := r.client.CreateLead(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Autotouch Lead",
			fmt.Sprintf("Could not create lead: %s", err.Error()),
		)
		return
	}

	state := mapLeadToModel(created, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read refreshes the lead state via GET /leads/{id}.
func (r *LeadResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state LeadResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	lead, err := r.client.GetLead(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error Reading Autotouch Lead",
			fmt.Sprintf("Could not read lead ID %s: %s", state.ID.ValueString(), err.Error()),
		)
		return
	}

	updated := mapLeadToModel(lead, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}

// Update updates scalar profile fields via PUT /leads/{id} (never sending email
// or phone) and merges changed contact channels via POST /leads/{id}/contact-channels.
func (r *LeadResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior LeadResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	leadID := prior.ID.ValueString()

	updateReq := &client.UpdateLeadRequest{
		FirstName:     plan.FirstName.ValueString(),
		LastName:      plan.LastName.ValueString(),
		Title:         plan.Title.ValueString(),
		CompanyName:   plan.CompanyName.ValueString(),
		CompanyDomain: plan.CompanyDomain.ValueString(),
		LinkedInURL:   plan.LinkedInURL.ValueString(),
		City:          plan.City.ValueString(),
		State:         plan.State.ValueString(),
		Country:       plan.Country.ValueString(),
		Location:      plan.Location.ValueString(),
		LeadStatus:    plan.LeadStatus.ValueString(),
		Notes:         plan.Notes.ValueString(),
	}

	updatedLead, err := r.client.UpdateLead(ctx, leadID, updateReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Autotouch Lead",
			fmt.Sprintf("Could not update lead ID %s: %s", leadID, err.Error()),
		)
		return
	}

	var channelReq client.ContactChannelsRequest
	if !plan.Email.IsNull() && plan.Email.ValueString() != "" && plan.Email.ValueString() != prior.Email.ValueString() {
		channelReq.Emails = []string{plan.Email.ValueString()}
	}
	if !plan.PhoneNumber.IsNull() && plan.PhoneNumber.ValueString() != "" && plan.PhoneNumber.ValueString() != prior.PhoneNumber.ValueString() {
		channelReq.Phones = []string{plan.PhoneNumber.ValueString()}
	}

	if len(channelReq.Emails) > 0 || len(channelReq.Phones) > 0 {
		chResp, err := r.client.AddLeadContactChannels(ctx, leadID, &channelReq)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Adding Autotouch Lead Contact Channels",
				fmt.Sprintf("Updated scalar profile fields, but could not merge contact channels for lead ID %s: %s", leadID, err.Error()),
			)
			return
		}
		if chResp != nil && chResp.Lead != nil {
			updatedLead = chResp.Lead
		}
	}

	state := mapLeadToModel(updatedLead, plan)
	if state.ID.ValueString() == "" {
		state.ID = types.StringValue(leadID)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Delete removes the lead via POST /leads/delete using canonical selection.mode="ids".
func (r *LeadResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state LeadResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.DeleteLeads(ctx, []string{state.ID.ValueString()}); err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			"Error Deleting Autotouch Lead",
			fmt.Sprintf("Could not delete lead ID %s: %s", state.ID.ValueString(), err.Error()),
		)
		return
	}
}

// ImportState imports an existing lead by its Autotouch ID.
func (r *LeadResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func mapLeadToModel(lead *client.Lead, ref LeadResourceModel) LeadResourceModel {
	if lead == nil {
		return ref
	}

	id := lead.ID
	if id == "" {
		id = ref.ID.ValueString()
	}

	emailVal := lead.ResolveEmail()
	if emailVal == "" && !ref.Email.IsNull() {
		emailVal = ref.Email.ValueString()
	}
	phoneVal := lead.ResolvePhone()
	if phoneVal == "" && !ref.PhoneNumber.IsNull() {
		phoneVal = ref.PhoneNumber.ValueString()
	}

	return LeadResourceModel{
		ID:            types.StringValue(id),
		Email:         optionalString(emailVal, ref.Email),
		FirstName:     optionalString(lead.FirstName, ref.FirstName),
		LastName:      optionalString(lead.LastName, ref.LastName),
		FullName:      types.StringValue(lead.FullName),
		Title:         optionalString(lead.Title, ref.Title),
		CompanyName:   optionalString(lead.CompanyName, ref.CompanyName),
		CompanyDomain: optionalString(lead.CompanyDomain, ref.CompanyDomain),
		CompanyID:     types.StringValue(lead.CompanyID),
		LinkedInURL:   optionalString(lead.LinkedInURL, ref.LinkedInURL),
		PhoneNumber:   optionalString(phoneVal, ref.PhoneNumber),
		City:          optionalString(lead.City, ref.City),
		State:         optionalString(lead.State, ref.State),
		Country:       optionalString(lead.Country, ref.Country),
		Location:      optionalString(lead.Location, ref.Location),
		LeadStatus:    optionalString(lead.LeadStatus, ref.LeadStatus),
		Notes:         optionalString(lead.Notes, ref.Notes),
		CreatedAt:     types.StringValue(lead.CreatedAt),
		UpdatedAt:     types.StringValue(lead.UpdatedAt),
	}
}
