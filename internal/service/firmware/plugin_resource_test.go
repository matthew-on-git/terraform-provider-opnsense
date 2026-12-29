// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package firmware

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

func TestPluginInstallWaitsForBusyJobThenConfirmsPackage(t *testing.T) {
	previous := pluginPollInterval
	pluginPollInterval = 0
	t.Cleanup(func() { pluginPollInterval = previous })

	var mu sync.Mutex
	running := false
	installed := false
	log := "old\n***DONE***"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch req.URL.Path {
		case "/api/core/firmware/running":
			if running {
				running = false
				_, _ = io.WriteString(w, `{"status":"1"}`)
				return
			}
			_, _ = io.WriteString(w, `{"status":"0"}`)
		case "/api/core/firmware/upgradestatus":
			status := "running"
			if !running && strings.Contains(log, "os-lldpd") {
				status = "done"
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"status": status, "log": log})
		case "/api/core/firmware/install/os-lldpd":
			if req.Method != http.MethodPost {
				t.Errorf("method = %s", req.Method)
			}
			running = true
			log = "install os-lldpd\n***DONE***"
			installed = true
			_, _ = io.WriteString(w, `{"status":"ok","msg_uuid":"job-1"}`)
		case "/api/core/firmware/info":
			flag := "0"
			if installed {
				flag = "1"
			}
			_, _ = io.WriteString(w, `{"plugin":[{"name":"os-lldpd","version":"1.2","installed":"`+flag+`","configured":"`+flag+`"}]}`)
		default:
			http.NotFound(w, req)
		}
	}))
	defer server.Close()

	resource := &pluginResource{client: testClient(t, server.URL)}
	if err := resource.changePlugin(context.Background(), "os-lldpd", "install"); err != nil {
		t.Fatal(err)
	}
	got, err := readPlugin(context.Background(), resource.client, "os-lldpd")
	if err != nil {
		t.Fatal(err)
	}
	if !got.installed || got.version != "1.2" {
		t.Fatalf("plugin = %+v", got)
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
