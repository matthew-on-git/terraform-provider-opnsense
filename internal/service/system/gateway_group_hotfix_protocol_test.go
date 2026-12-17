// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package system_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestGatewayGroupHotfixVersionCreateAndRefresh(t *testing.T) {
	for _, version := range []string{"26.7.10p2", "26.7.11p1", "26.7.7p2_1", "26.7.7", "27.1"} {
		t.Run(version, func(t *testing.T) {
			api := &groupAPI{version: version}
			httpServer := httptest.NewServer(api)
			defer httpServer.Close()
			server, schemas := groupServer(t, httpServer.URL)
			schema := schemas.ResourceSchemas[groupType]
			created := groupApply(t, server, schema, groupNull(t, schema), groupValue(t, schema, groupValues()), nil)
			if groupErrors(created.Diagnostics) {
				t.Fatal(created.Diagnostics)
			}
			adds, saves, activations := api.adds, api.saves, api.activations
			refreshed, err := server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: groupType, CurrentState: created.NewState, Private: created.Private})
			if err != nil {
				t.Fatal(err)
			}
			if groupErrors(refreshed.Diagnostics) {
				t.Fatal(refreshed.Diagnostics)
			}
			if api.adds != adds || api.saves != saves || api.activations != activations {
				t.Fatal("refresh mutated gateway group")
			}
		})
	}
}
