package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Autotouch-AI/terraform-provider-autotouch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	envAPIKey  = "AUTOTOUCH_API_KEY"
	envBaseURL = "AUTOTOUCH_BASE_URL"
)

// Ensure AutotouchProvider satisfies the provider.Provider interface.
var _ provider.Provider = &AutotouchProvider{}

// AutotouchProvider defines the Terraform provider implementation for Autotouch AI.
type AutotouchProvider struct {
	// version is set to the provider version on release, "dev" when built locally.
	version string
}

// AutotouchProviderModel maps provider schema configuration to Go types.
type AutotouchProviderModel struct {
	APIKey  types.String `tfsdk:"api_key"`
	BaseURL types.String `tfsdk:"base_url"`
}

// New returns a provider factory function for the Terraform Plugin Framework.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AutotouchProvider{
			version: version,
		}
	}
}

// Metadata returns the provider type name and version.
func (p *AutotouchProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "autotouch"
	resp.Version = p.version
}

// Schema defines the provider-level configuration schema.
func (p *AutotouchProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Terraform provider for managing leads and companies in [Autotouch AI](https://www.autotouch.ai).",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "Autotouch Developer API Key (`Authorization: Bearer <api_key>`). Can also be set via the `AUTOTOUCH_API_KEY` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Autotouch REST API base URL. Defaults to `https://app.autotouch.ai/api`. Can also be set via the `AUTOTOUCH_BASE_URL` environment variable.",
				Optional:            true,
			},
		},
	}
}

// Configure prepares the Autotouch API client for data sources and resources.
func (p *AutotouchProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config AutotouchProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown Autotouch API Key",
			"The provider cannot create the Autotouch API client because api_key is unknown. "+
				"Either apply the source of the value first or set the AUTOTOUCH_API_KEY environment variable.",
		)
	}
	if config.BaseURL.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("base_url"),
			"Unknown Autotouch Base URL",
			"The provider cannot create the Autotouch API client because base_url is unknown. "+
				"Either apply the source of the value first or set the AUTOTOUCH_BASE_URL environment variable.",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := strings.TrimSpace(os.Getenv(envAPIKey))
	if !config.APIKey.IsNull() && strings.TrimSpace(config.APIKey.ValueString()) != "" {
		apiKey = strings.TrimSpace(config.APIKey.ValueString())
	}

	baseURL := strings.TrimSpace(os.Getenv(envBaseURL))
	if !config.BaseURL.IsNull() && strings.TrimSpace(config.BaseURL.ValueString()) != "" {
		baseURL = strings.TrimSpace(config.BaseURL.ValueString())
	}
	if baseURL == "" {
		baseURL = client.DefaultBaseURL
	}

	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Missing Autotouch API Key",
			"The provider requires an Autotouch Developer API Key. "+
				"Set the api_key attribute in the provider block or set the AUTOTOUCH_API_KEY environment variable.",
		)
		return
	}

	userAgent := fmt.Sprintf("terraform-provider-autotouch/%s", p.version)
	apiClient, err := client.NewClient(apiKey, baseURL, client.WithUserAgent(userAgent))
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Autotouch API Client",
			fmt.Sprintf("An error occurred while initializing the Autotouch API client: %s", err.Error()),
		)
		return
	}

	resp.DataSourceData = apiClient
	resp.ResourceData = apiClient
}

// Resources registers the resources supported by the Autotouch provider.
func (p *AutotouchProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewLeadResource,
		NewCompanyResource,
	}
}

// DataSources registers the data sources supported by the Autotouch provider.
func (p *AutotouchProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAuthCheckDataSource,
	}
}

// optionalString preserves null when an optional attribute was unset and the API returns "".
func optionalString(apiVal string, prior types.String) types.String {
	if apiVal != "" {
		return types.StringValue(apiVal)
	}
	if prior.IsNull() {
		return types.StringNull()
	}
	return types.StringValue("")
}
