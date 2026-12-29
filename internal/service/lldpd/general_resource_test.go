// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package lldpd

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

func TestLLDPGeneralSavesEnabledSettingsAndReadsThemBack(t *testing.T) {
	var posted map[string]map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/api/lldpd/general/set":
			if err := json.NewDecoder(req.Body).Decode(&posted); err != nil {
				t.Errorf("decode: %v", err)
			}
			_, _ = io.WriteString(w, `{"result":"saved"}`)
		case "/api/lldpd/service/reconfigure":
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		case "/api/lldpd/general/get":
			_, _ = io.WriteString(w, `{"general":{"enabled":"1","cdp":"0","fdp":"0","edp":"0","sonmp":"0","agentx":"0","interface":"igc0"}}`)
		default:
			http.NotFound(w, req)
		}
	}))
	defer server.Close()

	client := testClient(t, server.URL)
	plan := generalModel{
		Enabled: types.BoolValue(true), CDP: types.BoolValue(false), FDP: types.BoolValue(false),
		EDP: types.BoolValue(false), SONMP: types.BoolValue(false), AgentX: types.BoolValue(false),
		Interface: types.StringValue("igc0"),
	}
	if err := opnsense.UpdateSingleton(context.Background(), client, generalReqOpts, plan.toAPI()); err != nil {
		t.Fatal(err)
	}
	if posted["general"]["enabled"] != "1" || posted["general"]["interface"] != "igc0" {
		t.Fatalf("posted = %#v", posted["general"])
	}
	got, err := opnsense.GetSingleton[generalAPI](context.Background(), client, generalReqOpts)
	if err != nil {
		t.Fatal(err)
	}
	plan.fromAPI(got)
	if !plan.Enabled.ValueBool() || plan.Interface.ValueString() != "igc0" || plan.ID.ValueString() != "lldpd" {
		t.Fatalf("readback = %+v", plan)
	}
}

func testClient(t *testing.T, baseURL string) *opnsense.Client {
	t.Helper()
	client, err := opnsense.NewClient(opnsense.ClientConfig{BaseURL: baseURL, APIKey: "test", APISecret: "test", RetryMax: 1})
	if err != nil {
		t.Fatal(err)
	}
	return client
}
