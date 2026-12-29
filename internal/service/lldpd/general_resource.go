// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package lldpd

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

var (
	_ resource.Resource                = &generalResource{}
	_ resource.ResourceWithImportState = &generalResource{}
)

type generalResource struct{ client *opnsense.Client }

func newGeneralResource() resource.Resource { return &generalResource{} }

func (r *generalResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lldpd_general"
}

func (r *generalResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	flag := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), MarkdownDescription: description}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the os-lldpd service settings. The os-lldpd plugin must already be installed; use `opnsense_firmware_plugin` for that. Destroy disables LLDP and clears the other settings. It does not uninstall the plugin. Neighbor output from `lldpd/service/neighbor` is raw text and is not managed here.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Singleton identifier `lldpd`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"enabled":   flag("Enable the LLDP daemon."),
			"cdp":       flag("Enable Cisco Discovery Protocol."),
			"fdp":       flag("Enable Foundry Discovery Protocol."),
			"edp":       flag("Enable Extreme Discovery Protocol."),
			"sonmp":     flag("Enable SynOptics Network Management Protocol."),
			"agentx":    flag("Enable the AgentX SNMP subagent."),
			"interface": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), MarkdownDescription: "Interfaces lldpd should listen on. Empty uses the plugin default."},
		},
	}
}

func (r *generalResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*opnsense.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Provider Data", "Expected *opnsense.Client.")
		return
	}
	r.client = client
}

func (r *generalResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan generalModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := opnsense.UpdateSingleton(ctx, r.client, generalReqOpts, plan.toAPI()); err != nil {
		resp.Diagnostics.AddError("Error saving LLDP settings", lldpError(err))
		return
	}
	saved, err := opnsense.GetSingleton[generalAPI](ctx, r.client, generalReqOpts)
	if err != nil {
		plan.ID = types.StringValue(generalID)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError("LLDP settings were saved but could not be read back", lldpError(err))
		return
	}
	plan.fromAPI(saved)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *generalResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state generalModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, err := opnsense.GetSingleton[generalAPI](ctx, r.client, generalReqOpts)
	if err != nil {
		resp.Diagnostics.AddError("Error reading LLDP settings", lldpError(err))
		return
	}
	state.fromAPI(got)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *generalResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan generalModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := opnsense.UpdateSingleton(ctx, r.client, generalReqOpts, plan.toAPI()); err != nil {
		resp.Diagnostics.AddError("Error saving LLDP settings", lldpError(err))
		return
	}
	saved, err := opnsense.GetSingleton[generalAPI](ctx, r.client, generalReqOpts)
	if err != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError("LLDP settings were saved but could not be read back", lldpError(err))
		return
	}
	plan.fromAPI(saved)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *generalResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	disabled := generalModel{
		Enabled: types.BoolValue(false), CDP: types.BoolValue(false), FDP: types.BoolValue(false),
		EDP: types.BoolValue(false), SONMP: types.BoolValue(false), AgentX: types.BoolValue(false),
		Interface: types.StringValue(""),
	}
	if err := opnsense.UpdateSingleton(ctx, r.client, generalReqOpts, disabled.toAPI()); err != nil {
		resp.Diagnostics.AddError("Error disabling LLDP", lldpError(err))
	}
}

func (r *generalResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != generalID {
		resp.Diagnostics.AddError("Invalid LLDP import ID", "Import ID must be lldpd.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), generalID)...)
}

func lldpError(err error) string {
	var missing *opnsense.PluginNotFoundError
	if errors.As(err, &missing) {
		return "The os-lldpd plugin is not installed. Install it with opnsense_firmware_plugin before managing LLDP settings. " + err.Error()
	}
	return err.Error()
}
