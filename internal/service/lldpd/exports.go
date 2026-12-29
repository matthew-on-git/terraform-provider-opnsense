// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

// Package lldpd manages the os-lldpd plugin settings.
package lldpd

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Resources returns LLDP resource types.
func Resources() []func() resource.Resource {
	return []func() resource.Resource{newGeneralResource}
}

// DataSources returns LLDP data source types.
func DataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{newGeneralDataSource}
}
