// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package lldpd

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

var _ datasource.DataSource = &generalDataSource{}

type generalDataSource struct{ client *opnsense.Client }

func newGeneralDataSource() datasource.DataSource { return &generalDataSource{} }

func (d *generalDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lldpd_general"
}

func (d *generalDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	flag := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{Computed: true, MarkdownDescription: description}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the os-lldpd service settings. The plugin must be installed.",
		Attributes: map[string]schema.Attribute{
			"id":        schema.StringAttribute{Computed: true, MarkdownDescription: "Singleton identifier `lldpd`."},
			"enabled":   flag("Whether the LLDP daemon is enabled."),
			"cdp":       flag("Whether Cisco Discovery Protocol is enabled."),
			"fdp":       flag("Whether Foundry Discovery Protocol is enabled."),
			"edp":       flag("Whether Extreme Discovery Protocol is enabled."),
			"sonmp":     flag("Whether SynOptics Network Management Protocol is enabled."),
			"agentx":    flag("Whether the AgentX SNMP subagent is enabled."),
			"interface": schema.StringAttribute{Computed: true, MarkdownDescription: "Interfaces lldpd listens on."},
		},
	}
}

func (d *generalDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*opnsense.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Provider Data", "Expected *opnsense.Client.")
		return
	}
	d.client = client
}

func (d *generalDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	got, err := opnsense.GetSingleton[generalAPI](ctx, d.client, generalReqOpts)
	if err != nil {
		resp.Diagnostics.AddError("Error reading LLDP settings", lldpError(err))
		return
	}
	var state generalModel
	state.fromAPI(got)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
