package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type flagsDataSource struct{ client *Client }

type flagsModel struct {
	Keys types.List `tfsdk:"keys"`
}

func newFlagsDataSource() datasource.DataSource { return &flagsDataSource{} }

func (d *flagsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_flags"
}

func (d *flagsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The keys of the project's active flags.",
		Attributes: map[string]schema.Attribute{
			"keys": schema.ListAttribute{Computed: true, ElementType: types.StringType},
		},
	}
}

func (d *flagsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if client, ok := req.ProviderData.(*Client); ok {
		d.client = client
	}
}

func (d *flagsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	flags, err := d.client.List(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Could not list the flags", err.Error())
		return
	}
	keys := make([]string, 0, len(flags))
	for _, flag := range flags {
		keys = append(keys, flag.Key)
	}
	list, diags := types.ListValueFrom(ctx, types.StringType, keys)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &flagsModel{Keys: list})...)
}
