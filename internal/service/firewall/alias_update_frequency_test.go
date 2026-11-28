// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package firewall

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAliasUpdateFrequencyValidation(t *testing.T) {
	for _, aliasType := range []string{"urltable", "urljson"} {
		for _, tc := range []struct {
			name    string
			value   types.String
			invalid bool
		}{
			{"daily", types.StringValue("1"), false},
			{"fractional", types.StringValue("0.25"), false},
			{"unknown", types.StringUnknown(), false},
			{"null", types.StringNull(), aliasType == "urltable"},
			{"empty", types.StringValue(""), aliasType == "urltable"},
			{"zero", types.StringValue("0"), true},
			{"negative", types.StringValue("-1"), true},
			{"malformed", types.StringValue("daily"), true},
			{"nan", types.StringValue("NaN"), true},
			{"infinite", types.StringValue("+Inf"), true},
		} {
			t.Run(aliasType+"/"+tc.name, func(t *testing.T) {
				model := AliasResourceModel{Type: types.StringValue(aliasType), UpdateFreq: tc.value}
				if aliasType == "urljson" {
					model.PathExpression = types.StringValue(".networks[]")
				}
				var resp resource.ValidateConfigResponse
				validateAliasModel(context.Background(), model, &resp)
				if resp.Diagnostics.HasError() != tc.invalid {
					t.Fatalf("invalid=%v, diagnostics=%v", tc.invalid, resp.Diagnostics)
				}
			})
		}
	}
	for _, aliasType := range []string{"host", "network", "port", "url", "geoip", "networkgroup", "mac", "asn", "dynipv6host", "authgroup", "internal", "external"} {
		t.Run(aliasType+"/inapplicable", func(t *testing.T) {
			model := AliasResourceModel{Type: types.StringValue(aliasType), UpdateFreq: types.StringValue("1")}
			if aliasType == "dynipv6host" {
				model.Interface = types.StringValue("wan")
			}
			var resp resource.ValidateConfigResponse
			validateAliasModel(context.Background(), model, &resp)
			if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Summary() != "Inapplicable Alias Field" {
				t.Fatalf("expected interval applicability error, got %v", resp.Diagnostics)
			}
		})
	}
}

func TestAliasJSONUpdateFrequencyRoundTrip(t *testing.T) {
	ctx := context.Background()
	var api aliasAPIResponse
	if err := json.Unmarshal([]byte(`{"name":"json_feed","type":"urljson","content":"https://example.com/networks.json","updatefreq":"0.25","path_expression":".networks[]"}`), &api); err != nil {
		t.Fatal(err)
	}
	var model AliasResourceModel
	model.fromAPI(ctx, &api, "fixture")
	var validation resource.ValidateConfigResponse
	validateAliasModel(ctx, model, &validation)
	if validation.Diagnostics.HasError() {
		t.Fatalf("JSON URL interval from API rejected: %v", validation.Diagnostics)
	}
	request := model.toAPI(ctx)
	if request.Type != "urljson" || request.UpdateFreq != "0.25" || request.PathExpression != ".networks[]" {
		t.Fatalf("JSON URL interval lost: %#v", request)
	}
}
