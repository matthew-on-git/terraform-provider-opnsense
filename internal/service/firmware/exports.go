// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

// Package firmware manages OPNsense firmware plugin installation.
package firmware

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Resources returns firmware resource types.
func Resources() []func() resource.Resource {
	return []func() resource.Resource{newPluginResource}
}

// DataSources returns firmware data source types.
func DataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{newPluginDataSource}
}
