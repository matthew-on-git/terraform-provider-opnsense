// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package unbound

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// OPNsense 26.7.11 (opnsense/core#10914) replaced the general.safesearch
// boolean with general.safesearch_providers, a multiple-choice field of search
// providers. Its migration selects every provider where safesearch was 1.
// safe_search keeps its boolean meaning on both shapes: true is every provider
// the appliance offers, false is none. A partial selection has no boolean
// equivalent, so it is reported as an error instead of being read as either.

const (
	safeSearchLegacyField    = "safesearch"
	safeSearchProvidersField = "safesearch_providers"
)

// safeSearchSetting is the appliance's SafeSearch setting in boolean terms.
type safeSearchSetting struct {
	// Value is "0" or "1".
	Value string
	// Providers lists every provider the appliance offers, sorted. It is nil
	// on an appliance that still has the legacy boolean.
	Providers []string
}

// payload returns the general-branch fields that set SafeSearch to desired
// ("0" or "1") in the appliance's own shape.
func (s safeSearchSetting) payload(desired string) map[string]any {
	if s.Providers == nil {
		return map[string]any{safeSearchLegacyField: desired}
	}
	if desired == "1" {
		return map[string]any{safeSearchProvidersField: strings.Join(s.Providers, ",")}
	}
	return map[string]any{safeSearchProvidersField: ""}
}

// hasSafeSearchProviders reports whether the general branch carries the
// provider selection rather than the legacy boolean.
func hasSafeSearchProviders(general map[string]json.RawMessage) bool {
	if _, legacy := general[safeSearchLegacyField]; legacy {
		return false
	}
	raw, ok := general[safeSearchProvidersField]
	return ok && len(bytesTrim(raw)) > 0 && string(bytesTrim(raw)) != "null"
}

// parseSafeSearchProviders reads general.safesearch_providers, an option map
// of {"<provider>": {"value": "<label>", "selected": 0|1}}.
func parseSafeSearchProviders(raw json.RawMessage) (safeSearchSetting, error) {
	var options map[string]struct {
		Selected json.Number `json:"selected"`
	}
	if err := json.Unmarshal(raw, &options); err != nil {
		return safeSearchSetting{}, fmt.Errorf("general.safesearch_providers is not an option map: %w", err)
	}
	if len(options) == 0 {
		return safeSearchSetting{}, errors.New("general.safesearch_providers offers no providers")
	}
	providers := make([]string, 0, len(options))
	selected := make([]string, 0, len(options))
	for provider, option := range options {
		providers = append(providers, provider)
		switch option.Selected.String() {
		case "0":
		case "1":
			selected = append(selected, provider)
		default:
			return safeSearchSetting{}, fmt.Errorf("general.safesearch_providers.%s has invalid selection %q", provider, option.Selected.String())
		}
	}
	sort.Strings(providers)
	sort.Strings(selected)
	setting := safeSearchSetting{Providers: providers}
	switch len(selected) {
	case 0:
		setting.Value = "0"
	case len(providers):
		setting.Value = "1"
	default:
		return safeSearchSetting{}, fmt.Errorf("SafeSearch is forced for only some providers (%s of %s); safe_search can represent all providers or none", strings.Join(selected, ", "), strings.Join(providers, ", "))
	}
	return setting, nil
}

// readSafeSearchSetting reads SafeSearch from either shape of the general
// branch. Both fields absent, or a legacy value other than 0 or 1, is a
// malformed response.
func readSafeSearchSetting(general map[string]json.RawMessage) (safeSearchSetting, error) {
	if hasSafeSearchProviders(general) {
		setting, err := parseSafeSearchProviders(general[safeSearchProvidersField])
		if err != nil {
			return safeSearchSetting{}, fmt.Errorf("malformed Unbound settings response: %w", err)
		}
		return setting, nil
	}
	var value string
	if raw, ok := general[safeSearchLegacyField]; !ok || json.Unmarshal(raw, &value) != nil || (value != "0" && value != "1") {
		return safeSearchSetting{}, errors.New("malformed Unbound settings response: general.safesearch is absent or invalid")
	}
	return safeSearchSetting{Value: value}, nil
}
