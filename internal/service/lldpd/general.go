// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package lldpd

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

const generalID = "lldpd"

var generalReqOpts = opnsense.ReqOpts{
	GetEndpoint:         "/api/lldpd/general/get",
	UpdateEndpoint:      "/api/lldpd/general/set",
	ReconfigureEndpoint: "/api/lldpd/service/reconfigure",
	Monad:               "general",
}

type generalModel struct {
	ID        types.String `tfsdk:"id"`
	Enabled   types.Bool   `tfsdk:"enabled"`
	CDP       types.Bool   `tfsdk:"cdp"`
	FDP       types.Bool   `tfsdk:"fdp"`
	EDP       types.Bool   `tfsdk:"edp"`
	SONMP     types.Bool   `tfsdk:"sonmp"`
	AgentX    types.Bool   `tfsdk:"agentx"`
	Interface types.String `tfsdk:"interface"`
}

type generalAPI struct {
	Enabled   string `json:"enabled"`
	CDP       string `json:"cdp"`
	FDP       string `json:"fdp"`
	EDP       string `json:"edp"`
	SONMP     string `json:"sonmp"`
	AgentX    string `json:"agentx"`
	Interface string `json:"interface"`
}

func (m generalModel) toAPI() *generalAPI {
	return &generalAPI{
		Enabled:   opnsense.BoolToString(m.Enabled.ValueBool()),
		CDP:       opnsense.BoolToString(m.CDP.ValueBool()),
		FDP:       opnsense.BoolToString(m.FDP.ValueBool()),
		EDP:       opnsense.BoolToString(m.EDP.ValueBool()),
		SONMP:     opnsense.BoolToString(m.SONMP.ValueBool()),
		AgentX:    opnsense.BoolToString(m.AgentX.ValueBool()),
		Interface: m.Interface.ValueString(),
	}
}

func (m *generalModel) fromAPI(api *generalAPI) {
	m.ID = types.StringValue(generalID)
	m.Enabled = types.BoolValue(opnsense.StringToBool(api.Enabled))
	m.CDP = types.BoolValue(opnsense.StringToBool(api.CDP))
	m.FDP = types.BoolValue(opnsense.StringToBool(api.FDP))
	m.EDP = types.BoolValue(opnsense.StringToBool(api.EDP))
	m.SONMP = types.BoolValue(opnsense.StringToBool(api.SONMP))
	m.AgentX = types.BoolValue(opnsense.StringToBool(api.AgentX))
	m.Interface = types.StringValue(api.Interface)
}
