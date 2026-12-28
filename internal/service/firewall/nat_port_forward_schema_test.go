// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package firewall

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNatPortForwardSourceNetDefaultMatchesOPNsenseUnset(t *testing.T) {
	var resp resource.SchemaResponse
	(&natPortForwardResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["source_net"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("source_net attribute type = %T, want schema.StringAttribute", resp.Schema.Attributes["source_net"])
	}
	if attr.Default == nil {
		t.Fatal("source_net default is nil, want empty string default")
	}

	defaultResp := &defaults.StringResponse{}
	attr.Default.DefaultString(context.Background(), defaults.StringRequest{}, defaultResp)
	if defaultResp.Diagnostics.HasError() {
		t.Fatalf("source_net default diagnostics: %s", defaultResp.Diagnostics.Errors())
	}
	if got := defaultResp.PlanValue.ValueString(); got != "" {
		t.Fatalf("source_net default = %q, want empty string", got)
	}
}

func TestNatPortForwardNoRedirectValidation(t *testing.T) {
	r := &natPortForwardResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	tests := []struct {
		name    string
		model   NatPortForwardResourceModel
		wantErr bool
	}{
		{name: "redirect requires target", model: NatPortForwardResourceModel{NoRedirect: types.BoolValue(false), Target: types.StringNull(), LocalPort: types.StringValue("80")}, wantErr: true},
		{name: "no redirect rejects target", model: NatPortForwardResourceModel{NoRedirect: types.BoolValue(true), Target: types.StringValue("10.0.0.1"), LocalPort: types.StringValue("")}, wantErr: true},
		{name: "no redirect allows empty target", model: NatPortForwardResourceModel{NoRedirect: types.BoolValue(true), Target: types.StringValue(""), LocalPort: types.StringValue("")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.model.Interface = types.StringValue("wan")
			tt.model.DestinationNet = types.StringValue("wanip")
			tt.model.DestinationPort = types.StringValue("443")
			tt.model.Interfaces = types.SetNull(types.StringType)
			tt.model.Categories = types.SetNull(types.StringType)
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(context.Background(), &tt.model); diags.HasError() {
				t.Fatalf("set config: %v", diags)
			}
			var response resource.ValidateConfigResponse
			validateNATModel(context.Background(), tt.model, &response)
			if response.Diagnostics.HasError() != tt.wantErr {
				t.Fatalf("diagnostics = %v, want error %t", response.Diagnostics, tt.wantErr)
			}
		})
	}
}
