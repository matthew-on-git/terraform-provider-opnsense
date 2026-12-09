// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package unbound

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// safeSearchProvidersJSON is general.safesearch_providers as core 26.7.11
// returns it, with the named providers selected.
func safeSearchProvidersJSON(selected ...string) string {
	all := []string{"google", "duckduckgo", "bing", "youtube", "pixabay", "ecosia"}
	parts := make([]string, 0, len(all))
	for _, provider := range all {
		flag := "0"
		for _, s := range selected {
			if s == provider {
				flag = "1"
			}
		}
		parts = append(parts, `"`+provider+`":{"value":"`+provider+`","selected":`+flag+`}`)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func TestReadSafeSearchSettingProviders(t *testing.T) {
	all := []string{"google", "duckduckgo", "bing", "youtube", "pixabay", "ecosia"}
	for name, tc := range map[string]struct {
		selected []string
		want     string
		wantErr  string
	}{
		"none":    {want: "0"},
		"all":     {selected: all, want: "1"},
		"partial": {selected: []string{"google", "youtube"}, wantErr: "only some providers (google, youtube of bing, duckduckgo, ecosia, google, pixabay, youtube)"},
	} {
		t.Run(name, func(t *testing.T) {
			general := map[string]json.RawMessage{safeSearchProvidersField: json.RawMessage(safeSearchProvidersJSON(tc.selected...))}
			got, err := readSafeSearchSetting(general)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Value != tc.want || strings.Join(got.Providers, ",") != "bing,duckduckgo,ecosia,google,pixabay,youtube" {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestReadSafeSearchSettingMalformed(t *testing.T) {
	for name, general := range map[string]map[string]json.RawMessage{
		"both absent":       {},
		"legacy invalid":    {safeSearchLegacyField: json.RawMessage(`"2"`)},
		"providers list":    {safeSearchProvidersField: json.RawMessage(`["google"]`)},
		"providers empty":   {safeSearchProvidersField: json.RawMessage(`{}`)},
		"invalid selection": {safeSearchProvidersField: json.RawMessage(`{"google":{"value":"Google","selected":2}}`)},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := readSafeSearchSetting(general); err == nil || !strings.HasPrefix(err.Error(), "malformed Unbound settings response") {
				t.Fatalf("got %+v, %v; want a malformed-response error", got, err)
			}
		})
	}
}

func TestReadSafeSearchSettingLegacy(t *testing.T) {
	got, err := readSafeSearchSetting(map[string]json.RawMessage{safeSearchLegacyField: json.RawMessage(`"1"`)})
	if err != nil || got.Value != "1" || got.Providers != nil {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestSafeSearchPayload(t *testing.T) {
	legacy := safeSearchSetting{Value: "0"}
	providers := safeSearchSetting{Value: "0", Providers: []string{"bing", "google"}}
	for name, tc := range map[string]struct {
		setting safeSearchSetting
		desired string
		want    string
	}{
		"legacy on":     {legacy, "1", `{"safesearch":"1"}`},
		"legacy off":    {legacy, "0", `{"safesearch":"0"}`},
		"providers on":  {providers, "1", `{"safesearch_providers":"bing,google"}`},
		"providers off": {providers, "0", `{"safesearch_providers":""}`},
	} {
		t.Run(name, func(t *testing.T) {
			body, err := json.Marshal(tc.setting.payload(tc.desired))
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != tc.want {
				t.Fatalf("payload = %s, want %s", body, tc.want)
			}
		})
	}
}

func TestUpdateDNSBLSafeSearchProviders(t *testing.T) {
	var posted []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case dnsblSettingsReqOpts.GetEndpoint:
			_, _ = w.Write([]byte(`{"unbound":{"general":{"safesearch_providers":` + safeSearchProvidersJSON() + `}}}`))
		case dnsblSettingsReqOpts.UpdateEndpoint:
			body, _ := io.ReadAll(r.Body)
			posted = append(posted, string(body))
			_, _ = w.Write([]byte(`{"result":"saved"}`))
		default:
			t.Errorf("unexpected route %s", r.URL.Path)
		}
	}))
	t.Cleanup(server.Close)
	client := testClient(t, server.URL)

	if err := updateDNSBLSafeSearch(context.Background(), client, "0"); err != nil {
		t.Fatal(err)
	}
	if len(posted) != 0 {
		t.Fatalf("an unchanged setting was written: %v", posted)
	}
	if err := updateDNSBLSafeSearch(context.Background(), client, "1"); err != nil {
		t.Fatal(err)
	}
	if len(posted) != 1 || !strings.Contains(posted[0], `"safesearch_providers":"bing,duckduckgo,ecosia,google,pixabay,youtube"`) || strings.Contains(posted[0], `"safesearch":`) {
		t.Fatalf("posted %v, want every provider in safesearch_providers and no legacy field", posted)
	}
}

func TestReadDNSBLLookupSafeSearchProviders(t *testing.T) {
	for name, tc := range map[string]struct {
		selected []string
		want     bool
		wantErr  bool
	}{
		"none":    {want: false},
		"all":     {selected: []string{"google", "duckduckgo", "bing", "youtube", "pixabay", "ecosia"}, want: true},
		"partial": {selected: []string{"bing"}, wantErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"unbound":{"general":{"safesearch_providers":` + safeSearchProvidersJSON(tc.selected...) + `}}}`))
			}))
			t.Cleanup(server.Close)
			got, err := readDNSBLLookupSafeSearch(context.Background(), testClient(t, server.URL))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("got %v, want an error for a partial selection", got)
				}
				return
			}
			if err != nil || got.IsNull() || got.ValueBool() != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
