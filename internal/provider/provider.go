package provider

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// New returns the provider for a version string.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &prodantixProvider{version: version} }
}

type prodantixProvider struct{ version string }

type providerModel struct {
	Host    types.String `tfsdk:"host"`
	Token   types.String `tfsdk:"token"`
	Project types.String `tfsdk:"project"`
}

func (p *prodantixProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "prodantix"
	resp.Version = p.version
}

func (p *prodantixProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Prodantix feature flags. Each attribute falls back to its PRODANTIX_ environment variable.",
		Attributes: map[string]schema.Attribute{
			"host":    schema.StringAttribute{Optional: true, Description: "The API host; PRODANTIX_HOST, else https://api.prodantix.com."},
			"token":   schema.StringAttribute{Optional: true, Sensitive: true, Description: "A member's access token; PRODANTIX_TOKEN."},
			"project": schema.StringAttribute{Optional: true, Description: "The project id; PRODANTIX_PROJECT."},
		},
	}
}

func pick(value types.String, env, fallback string) string {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		return value.ValueString()
	}
	if found := os.Getenv(env); found != "" {
		return found
	}
	return fallback
}

func (p *prodantixProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	client := &Client{
		Host:    pick(config.Host, "PRODANTIX_HOST", "https://api.prodantix.com"),
		Token:   pick(config.Token, "PRODANTIX_TOKEN", ""),
		Project: pick(config.Project, "PRODANTIX_PROJECT", ""),
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
	if client.Token == "" || client.Project == "" {
		resp.Diagnostics.AddError("Missing configuration", "Set token and project, or PRODANTIX_TOKEN and PRODANTIX_PROJECT.")
		return
	}
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *prodantixProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{newFlagResource}
}

func (p *prodantixProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newFlagsDataSource}
}
