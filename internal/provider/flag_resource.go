package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type flagResource struct{ client *Client }

type flagModel struct {
	Key               types.String `tfsdk:"key"`
	Description       types.String `tfsdk:"description"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	RolloutPercentage types.Int64  `tfsdk:"rollout_percentage"`
	Intent            types.String `tfsdk:"intent"`
}

func newFlagResource() resource.Resource { return &flagResource{} }

func (r *flagResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_flag"
}

func (r *flagResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An on-or-off feature flag. Destroying it archives the flag.",
		Attributes: map[string]schema.Attribute{
			"key":                schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"description":        schema.StringAttribute{Optional: true},
			"enabled":            schema.BoolAttribute{Required: true},
			"rollout_percentage": schema.Int64Attribute{Required: true, Description: "The share served, 0 to 100."},
			"intent":             schema.StringAttribute{Optional: true, Computed: true, Description: "release, experiment, operational, kill_switch, permission or sunset."},
		},
	}
}

func (r *flagResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if client, ok := req.ProviderData.(*Client); ok {
		r.client = client
	}
}

func toFlag(model flagModel) Flag {
	return Flag{
		Key:               model.Key.ValueString(),
		Description:       model.Description.ValueString(),
		Enabled:           model.Enabled.ValueBool(),
		Type:              "boolean",
		Intent:            model.Intent.ValueString(),
		RolloutPercentage: model.RolloutPercentage.ValueInt64(),
	}
}

func fromFlag(flag *Flag, model *flagModel) {
	model.Key = types.StringValue(flag.Key)
	if flag.Description != "" || !model.Description.IsNull() {
		model.Description = types.StringValue(flag.Description)
	}
	model.Enabled = types.BoolValue(flag.Enabled)
	model.RolloutPercentage = types.Int64Value(flag.RolloutPercentage)
	model.Intent = types.StringValue(flag.Intent)
}

func (r *flagResource) write(ctx context.Context, model *flagModel) error {
	written, err := r.client.Put(ctx, toFlag(*model))
	if err != nil {
		return err
	}
	fromFlag(written, model)
	return nil
}

func (r *flagResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var model flagModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, &model); err != nil {
		resp.Diagnostics.AddError("Could not create the flag", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *flagResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model flagModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	flag, err := r.client.Get(ctx, model.Key.ValueString())
	if NotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Could not read the flag", err.Error())
		return
	}
	fromFlag(flag, &model)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *flagResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var model flagModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, &model); err != nil {
		resp.Diagnostics.AddError("Could not update the flag", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *flagResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model flagModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Archive(ctx, model.Key.ValueString()); err != nil && !NotFound(err) {
		resp.Diagnostics.AddError("Could not archive the flag", err.Error())
	}
}

func (r *flagResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("key"), req.ID)...)
}
