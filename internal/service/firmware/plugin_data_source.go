// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package firmware

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

var _ datasource.DataSource = &pluginDataSource{}

type pluginDataSource struct{ client *opnsense.Client }

type pluginDataModel struct {
	Name       types.String `tfsdk:"name"`
	Installed  types.Bool   `tfsdk:"installed"`
	Configured types.Bool   `tfsdk:"configured"`
	Version    types.String `tfsdk:"version"`
}

func newPluginDataSource() datasource.DataSource { return &pluginDataSource{} }

func (d *pluginDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firmware_plugin"
}

func (d *pluginDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads one OPNsense plugin from `firmware/info`. A missing plugin is reported as not installed.",
		Attributes: map[string]schema.Attribute{
			"name":       schema.StringAttribute{Required: true, MarkdownDescription: "Plugin package name, for example `os-lldpd`."},
			"installed":  schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the package is installed."},
			"configured": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the package is in the configured firmware plugin list."},
			"version":    schema.StringAttribute{Computed: true, MarkdownDescription: "Installed version, or empty when the plugin is absent."},
		},
	}
}

func (d *pluginDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *pluginDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config pluginDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var info struct {
		Plugin []struct {
			Name       string `json:"name"`
			Version    string `json:"version"`
			Installed  string `json:"installed"`
			Configured string `json:"configured"`
		} `json:"plugin"`
	}
	if err := firmwareGet(ctx, d.client, "/api/core/firmware/info", &info); err != nil {
		resp.Diagnostics.AddError("Error reading OPNsense plugin", err.Error())
		return
	}
	config.Installed = types.BoolValue(false)
	config.Configured = types.BoolValue(false)
	config.Version = types.StringValue("")
	for _, plugin := range info.Plugin {
		if plugin.Name == config.Name.ValueString() {
			config.Installed = types.BoolValue(plugin.Installed == "1")
			config.Configured = types.BoolValue(plugin.Configured == "1")
			config.Version = types.StringValue(plugin.Version)
			break
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
