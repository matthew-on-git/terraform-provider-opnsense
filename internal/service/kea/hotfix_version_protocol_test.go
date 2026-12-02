// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package kea_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestKeaHotfixVersionCreateAndRefresh(t *testing.T) {
	for _, version := range []string{"26.7.10p1", "26.7.7p2", "26.7.7p2_1", "26.7.7", "27.1"} {
		t.Run(version, func(t *testing.T) {
			t.Run("DDNS", func(t *testing.T) {
				api := &ddnsAPI{version: version}
				h := httptest.NewServer(api)
				defer h.Close()
				server, schemas := optionServer(t, h.URL)
				schema := schemas.ResourceSchemas[ddnsType]
				config := optionValue(t, schema, map[string]any{"enabled": false})
				created := ddnsApply(t, server, optionNull(t, schema), config, config, nil)
				if optionErrors(created.Diagnostics) {
					t.Fatal(created.Diagnostics)
				}
				saves, activations := api.saves, api.activations
				refreshed := ddnsRead(t, server, created.NewState, created.Private)
				if optionErrors(refreshed.Diagnostics) {
					t.Fatal(refreshed.Diagnostics)
				}
				if api.saves != saves || api.activations != activations {
					t.Fatal("refresh mutated DDNS")
				}
			})
			t.Run("DHCPv4Option", func(t *testing.T) {
				api := &optionAPI{version: version}
				h := httptest.NewServer(api)
				defer h.Close()
				server, schemas := optionServer(t, h.URL)
				schema := schemas.ResourceSchemas[optionType]
				created := optionApply(t, server, schema, optionNull(t, schema), optionValue(t, schema, optionValues()), nil)
				if optionErrors(created.Diagnostics) {
					t.Fatal(created.Diagnostics)
				}
				adds, saves, activations := api.adds, api.saves, api.activations
				refreshed, err := server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: optionType, CurrentState: created.NewState, Private: created.Private})
				if err != nil {
					t.Fatal(err)
				}
				if optionErrors(refreshed.Diagnostics) {
					t.Fatal(refreshed.Diagnostics)
				}
				if api.adds != adds || api.saves != saves || api.activations != activations {
					t.Fatal("refresh mutated option")
				}
			})
		})
	}
}
