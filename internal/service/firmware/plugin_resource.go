// Copyright (c) Matthew Mellor
// SPDX-License-Identifier: MPL-2.0

package firmware

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/matthew-on-git/terraform-provider-opnsense/pkg/opnsense"
)

var pluginPollInterval = 2 * time.Second

var pluginNamePattern = regexp.MustCompile(`^os-[A-Za-z0-9][A-Za-z0-9+_.-]{0,62}$`)

var (
	_ resource.Resource                = &pluginResource{}
	_ resource.ResourceWithImportState = &pluginResource{}
)

type pluginResource struct{ client *opnsense.Client }

type pluginModel struct {
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Version types.String `tfsdk:"version"`
}

func newPluginResource() resource.Resource { return &pluginResource{} }

func (r *pluginResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firmware_plugin"
}

func (r *pluginResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Installs one OPNsense plugin package, such as `os-lldpd`. Create calls `firmware/install` and waits until the background pkg job finishes. Destroy calls `firmware/remove` and uninstalls the package. This needs the firmware API privilege.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Plugin package name, identical to `name`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required: true, MarkdownDescription: "Plugin package name. Must start with `os-`, for example `os-lldpd`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.RegexMatches(pluginNamePattern, "must be an os- plugin package name")},
			},
			"version": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Installed package version reported by firmware info.",
			},
		},
	}
}

func (r *pluginResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*opnsense.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Provider Data", "Expected *opnsense.Client.")
		return
	}
	r.client = client
}

func (r *pluginResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pluginModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.changePlugin(ctx, plan.Name.ValueString(), "install"); err != nil {
		resp.Diagnostics.AddError("Error installing OPNsense plugin", err.Error())
		return
	}
	got, err := readPlugin(ctx, r.client, plan.Name.ValueString())
	if err != nil || !got.installed {
		detail := "firmware install finished but the plugin is not installed"
		if err != nil {
			detail = err.Error()
		}
		resp.Diagnostics.AddError("OPNsense plugin was not installed", detail)
		return
	}
	plan.ID = types.StringValue(plan.Name.ValueString())
	plan.Version = types.StringValue(got.version)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pluginResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pluginModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	got, err := readPlugin(ctx, r.client, state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading OPNsense plugin", err.Error())
		return
	}
	if !got.installed {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Version = types.StringValue(got.version)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pluginResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("OPNsense plugin name cannot be updated", "Name forces replacement.")
}

func (r *pluginResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state pluginModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.changePlugin(ctx, state.Name.ValueString(), "remove"); err != nil {
		resp.Diagnostics.AddError("Error removing OPNsense plugin", err.Error())
		return
	}
	got, err := readPlugin(ctx, r.client, state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error confirming OPNsense plugin removal", err.Error())
		return
	}
	if got.installed {
		resp.Diagnostics.AddError("OPNsense plugin is still installed", state.Name.ValueString()+" remained installed after firmware remove.")
	}
}

func (r *pluginResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !pluginNamePattern.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid plugin import ID", "Import ID must be an os- plugin package name.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID)...)
}

func (r *pluginResource) changePlugin(ctx context.Context, name, action string) error {
	if err := waitForFirmwareIdle(ctx, r.client); err != nil {
		return err
	}
	var started struct {
		Status  string `json:"status"`
		Message string `json:"msg_uuid"`
	}
	if err := firmwarePost(ctx, r.client, "/api/core/firmware/"+action+"/"+name, &started); err != nil {
		return err
	}
	if started.Status != "ok" {
		return fmt.Errorf("firmware %s returned status %q", action, started.Status)
	}
	before, err := firmwareLog(ctx, r.client)
	if err != nil {
		return err
	}
	return waitForFirmwareJob(ctx, r.client, before)
}

type pluginInfo struct {
	installed bool
	version   string
}

func readPlugin(ctx context.Context, client *opnsense.Client, name string) (pluginInfo, error) {
	var info struct {
		Plugin []struct {
			Name      string `json:"name"`
			Version   string `json:"version"`
			Installed string `json:"installed"`
		} `json:"plugin"`
	}
	if err := firmwareGet(ctx, client, "/api/core/firmware/info", &info); err != nil {
		return pluginInfo{}, err
	}
	for _, plugin := range info.Plugin {
		if plugin.Name == name {
			return pluginInfo{installed: plugin.Installed == "1", version: plugin.Version}, nil
		}
	}
	return pluginInfo{}, nil
}

func waitForFirmwareIdle(ctx context.Context, client *opnsense.Client) error {
	for {
		running, err := firmwareRunning(ctx, client)
		if err != nil {
			return err
		}
		if !running {
			return nil
		}
		if err := sleepContext(ctx, pluginPollInterval); err != nil {
			return fmt.Errorf("timed out waiting for an existing firmware job to finish: %w", err)
		}
	}
}

func waitForFirmwareJob(ctx context.Context, client *opnsense.Client, previousLog string) error {
	sawBusy := false
	for {
		running, err := firmwareRunning(ctx, client)
		if err != nil {
			return err
		}
		status, err := firmwareStatus(ctx, client)
		if err != nil {
			return err
		}
		if running {
			sawBusy = true
		}
		finished := !running && (sawBusy || status.Log != previousLog)
		if finished {
			switch status.Status {
			case "done":
				return nil
			case "reboot":
				return fmt.Errorf("firmware job requested a reboot before it could be confirmed")
			case "error":
				return fmt.Errorf("firmware job failed: %s", lastLogLine(status.Log))
			default:
				return fmt.Errorf("firmware job stopped with status %q: %s", status.Status, lastLogLine(status.Log))
			}
		}
		if err := sleepContext(ctx, pluginPollInterval); err != nil {
			return fmt.Errorf("timed out waiting for the firmware job: %w", err)
		}
	}
}

type firmwareJobStatus struct {
	Status string `json:"status"`
	Log    string `json:"log"`
}

func firmwareLog(ctx context.Context, client *opnsense.Client) (string, error) {
	status, err := firmwareStatus(ctx, client)
	return status.Log, err
}

func firmwareStatus(ctx context.Context, client *opnsense.Client) (firmwareJobStatus, error) {
	var status firmwareJobStatus
	err := firmwareGet(ctx, client, "/api/core/firmware/upgradestatus", &status)
	return status, err
}

func firmwareRunning(ctx context.Context, client *opnsense.Client) (bool, error) {
	var body struct {
		Status string `json:"status"`
	}
	if err := firmwareGet(ctx, client, "/api/core/firmware/running", &body); err != nil {
		return false, err
	}
	return strings.TrimSpace(body.Status) == "1", nil
}

func firmwareGet(ctx context.Context, client *opnsense.Client, endpoint string, out any) error {
	return firmwareDo(ctx, client, http.MethodGet, endpoint, out)
}

func firmwarePost(ctx context.Context, client *opnsense.Client, endpoint string, out any) error {
	if err := client.LockMutex(ctx); err != nil {
		return err
	}
	defer client.UnlockMutex()
	return firmwareDo(ctx, client, http.MethodPost, endpoint, out)
}

func firmwareDo(ctx context.Context, client *opnsense.Client, method, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, client.BaseURL()+endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := client.HTTPClient().Do(req) //nolint:gosec // URL from provider-configured client
	if err != nil {
		return opnsense.NewServerError(endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if httpErr := opnsense.CheckHTTPError(resp.StatusCode, endpoint); httpErr != nil {
		return httpErr
	}
	if out == nil || len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode %s: %w", endpoint, err)
	}
	return nil
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func lastLogLine(log string) string {
	log = strings.TrimSpace(log)
	if log == "" {
		return "no firmware log"
	}
	lines := strings.Split(log, "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
