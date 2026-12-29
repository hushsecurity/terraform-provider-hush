package mcp_application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/assignment"
	"github.com/hushsecurity/terraform-provider-hush/internal/writeonly"
)

// customizeDiff refuses at plan time what heimdall refuses at apply. A value
// another resource supplies is unknown here and reads as empty, so each rule
// skips what it cannot see rather than guess.
func customizeDiff(ctx context.Context, d *schema.ResourceDiff, m any) error {
	if err := assignment.Validate(d, "assignment"); err != nil {
		return err
	}
	if err := validateToolOperations(d); err != nil {
		return err
	}
	if err := validateRateLimits(d); err != nil {
		return err
	}
	if err := validateScans(d); err != nil {
		return err
	}
	if err := planToolsRecompute(d); err != nil {
		return err
	}
	if err := validateAuth(d); err != nil {
		return err
	}
	if err := forceNewOnAuthChange(d); err != nil {
		return err
	}
	if !d.NewValueKnown("app_catalog_id") {
		return nil
	}
	appCatalogID := d.Get("app_catalog_id").(string)
	if err := validateEntrySettings(d, appCatalogID); err != nil {
		return err
	}
	// url_label and the credentials are only judged against the entry at
	// creation or when auth changes: url_label cannot change afterwards, and
	// a credential the entry needs was already given or the application would
	// not exist.
	if m == nil {
		return nil
	}
	c := m.(*client.Client)
	if d.Id() != "" && !d.HasChange("auth") {
		if d.HasChange("deployment_ids") {
			return validateConnector(ctx, d, c, appCatalogID, nil)
		}
		return nil
	}
	return validateAgainstEntry(ctx, d, c, appCatalogID)
}

// The Google and QuickBooks entries take a setting of their own, which their
// routes require and every other route refuses.
func validateEntrySettings(d *schema.ResourceDiff, appCatalogID string) error {
	google := client.IsGoogleMCPCatalogID(appCatalogID)
	hasProject := writeonly.IsSet(d, "google_project_id")
	switch {
	case google && !hasProject:
		return fmt.Errorf("google_project_id: required for %q", appCatalogID)
	case !google && hasProject && d.NewValueKnown("google_project_id"):
		return fmt.Errorf("google_project_id: only valid for the Google Workspace entries (%s)",
			strings.Join(client.GoogleMCPCatalogIDs, ", "))
	}

	quickbooks := appCatalogID == client.QuickBooksMCPCatalogID
	if !d.NewValueKnown("quickbooks") {
		return nil
	}
	hasCompany := len(d.Get("quickbooks").([]any)) > 0
	switch {
	case quickbooks && !hasCompany:
		return fmt.Errorf("quickbooks: a quickbooks block is required for %q", appCatalogID)
	case !quickbooks && hasCompany:
		return fmt.Errorf("quickbooks: only valid for %q", client.QuickBooksMCPCatalogID)
	}
	return nil
}

// entryShape is what the checks need of a catalog entry or a custom app.
type entryShape struct {
	labels             []string // one per address; empty strings for unlabelled ones
	manualRegistration bool
	tools              []string // the tools an application of it starts with
	authTypes          []string
	authRequired       bool
	connectorTypes     []string
}

// validateAgainstEntry reads the entry the application is created from. An
// entry that cannot be read is left to the apply -- a custom app declared in
// the same configuration does not exist yet -- except that a built-in id the
// catalog does not have is refused outright, since nothing will create it.
func validateAgainstEntry(ctx context.Context, d *schema.ResourceDiff, c *client.Client, appCatalogID string) error {
	var shape entryShape
	if name, custom := strings.CutPrefix(appCatalogID, client.CustomAppCatalogPrefix); custom {
		app, err := client.GetCustomMCPApplication(ctx, c, name)
		if err != nil {
			// A 404 is expected: a custom app declared in the same
			// configuration does not exist until the apply. Any other error
			// is skipped as well; heimdall checks again at apply, so a flaky
			// read here costs only the earlier message, not the outcome.
			return nil
		}
		for _, option := range app.URLs {
			shape.labels = append(shape.labels, labelOf(option))
		}
		for _, tool := range app.Tools {
			shape.tools = append(shape.tools, tool.Name)
		}
	} else {
		entry, err := client.GetMCPCatalogEntry(ctx, c, appCatalogID)
		if err != nil {
			var apiErr *client.APIError
			if errors.As(err, &apiErr) && apiErr.IsNotFound() {
				return fmt.Errorf("app_catalog_id: the catalog has no MCP entry %q", appCatalogID)
			}
			// Any other error only costs the earlier message: heimdall checks
			// again at apply.
			return nil
		}
		for _, option := range entry.URLs {
			shape.labels = append(shape.labels, labelOf(option))
		}
		// A hosted entry lists only labelled addresses, so none means one.
		if len(shape.labels) == 0 {
			shape.labels = []string{""}
		}
		shape.manualRegistration = entry.ManualRegistration
		shape.authTypes = entry.AuthTypes
		shape.authRequired = entry.AuthRequired
		shape.connectorTypes = entry.ConnectorTypes
		for _, tool := range entry.Tools {
			shape.tools = append(shape.tools, tool.Name)
		}
	}

	if err := validateURLLabel(d, appCatalogID, shape.labels); err != nil {
		return err
	}
	for _, attr := range []string{"rate_limit", "scan"} {
		if err := validateTargetToolNames(d, attr, appCatalogID, shape.tools); err != nil {
			return err
		}
	}
	if err := validateToolNames(d, appCatalogID, shape.tools); err != nil {
		return err
	}
	if err := validateAuthType(d, appCatalogID, shape); err != nil {
		return err
	}
	if err := validateConnector(ctx, d, c, appCatalogID, shape.connectorTypes); err != nil {
		return err
	}
	// heimdall refuses the create unless it gets both halves, or auth.
	hasSecret := writeonly.IsSet(d, "client_secret") || writeonly.IsSet(d, "client_secret_wo")
	hasAuth := !d.NewValueKnown("auth") || len(d.Get("auth").([]any)) > 0
	if shape.manualRegistration && !hasAuth && (!writeonly.IsSet(d, "client_id") || !hasSecret) {
		return fmt.Errorf("client_id: %q needs an OAuth app you registered with it; "+
			"set client_id and client_secret or client_secret_wo", appCatalogID)
	}
	return nil
}

func validateURLLabel(d *schema.ResourceDiff, appCatalogID string, labels []string) error {
	if !d.NewValueKnown("url_label") {
		return nil
	}
	label := d.Get("url_label").(string)
	if len(labels) <= 1 {
		if label != "" {
			return fmt.Errorf("url_label: %q has a single address and takes no label", appCatalogID)
		}
		return nil
	}
	for _, candidate := range labels {
		if candidate == label {
			return nil
		}
	}
	if label == "" {
		return fmt.Errorf("url_label: %q has several addresses; pick one of %s",
			appCatalogID, strings.Join(labels, ", "))
	}
	return fmt.Errorf("url_label: %q is not one of %s's labels: %s",
		label, appCatalogID, strings.Join(labels, ", "))
}

func labelOf(option client.URLOption) string {
	if option.Label == nil {
		return ""
	}
	return *option.Label
}

// validateToolNames refuses a tool_operation for a tool the application will
// not have. heimdall refuses it too, but only after the application exists,
// which leaves it tainted and replaced on the next apply for what is a typo.
func validateToolNames(d *schema.ResourceDiff, appCatalogID string, tools []string) error {
	if !d.NewValueKnown("tool_operation") {
		return nil
	}
	for _, v := range d.Get("tool_operation").(*schema.Set).List() {
		name, _ := v.(map[string]any)["name"].(string)
		if name != "" && !slices.Contains(tools, name) {
			return fmt.Errorf("tool_operation: %q has no tool %q (see the hush_mcp_catalog_entry "+
				"data source for its tools)", appCatalogID, name)
		}
	}
	return nil
}

// validateTargetToolNames is validateToolNames for the 'tool' targets of attr,
// rate_limit or scan.
func validateTargetToolNames(d *schema.ResourceDiff, attr, appCatalogID string, tools []string) error {
	if !d.NewValueKnown(attr) {
		return nil
	}
	for _, v := range d.Get(attr).(*schema.Set).List() {
		block := v.(map[string]any)
		name, _ := block["target"].(string)
		if block["target_type"] == "tool" && name != "" && !slices.Contains(tools, name) {
			return fmt.Errorf("%s: %q has no tool %q (see the hush_mcp_catalog_entry "+
				"data source for its tools)", attr, appCatalogID, name)
		}
	}
	return nil
}

func validateTargetsSet(d *schema.ResourceDiff, attr, noun string, targetTypes ...string) error {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() {
		return nil
	}
	blocks := raw.GetAttr(attr)
	if blocks.IsNull() || !blocks.IsKnown() {
		return nil
	}
	for it := blocks.ElementIterator(); it.Next(); {
		_, block := it.Element()
		if !block.IsKnown() || block.IsNull() {
			continue
		}
		targetType := block.GetAttr("target_type")
		if !targetType.IsKnown() || targetType.IsNull() || !slices.Contains(targetTypes, targetType.AsString()) {
			continue
		}
		target := block.GetAttr("target")
		if target.IsNull() || (target.IsKnown() && target.AsString() == "") {
			return fmt.Errorf("%s: a '%s' %s needs a target", attr, targetType.AsString(), noun)
		}
	}
	return nil
}

// validateAuth checks the auth block on its own; validateAuthType checks it
// against the entry.
func validateAuth(d *schema.ResourceDiff) error {
	if !d.NewValueKnown("auth") || len(d.Get("auth").([]any)) == 0 {
		return nil
	}
	if !d.NewValueKnown("auth.0.type") {
		return nil
	}
	set := func(name string) bool { return writeonly.IsSetNested(d, "auth", 0, name) }
	privileges := authPrivilegesSet(d)
	authType := d.Get("auth.0.type").(string)
	if authType == client.MCPAuthTypeConnector {
		if err := validateConnectorAuth(d, set, privileges); err != nil {
			return err
		}
	} else {
		switch {
		case set("access_credential_id") || privileges:
			return fmt.Errorf("auth: access_credential_id and access_privilege_ids are only valid "+
				"with type %q", client.MCPAuthTypeConnector)
		case set("secret") && set("secret_wo"):
			return fmt.Errorf("auth: secret and secret_wo are mutually exclusive")
		case !set("secret") && !set("secret_wo"):
			return fmt.Errorf("auth: one of secret or secret_wo is required")
		case set("secret_wo") && !set("secret_wo_version"):
			return fmt.Errorf("auth: secret_wo requires secret_wo_version")
		}
	}
	for _, rule := range [][2]string{
		{"username", client.MCPAuthTypeBasic},
		{"name", client.MCPAuthTypeHeader},
		{"client_id", client.MCPAuthTypeClientCredentials},
	} {
		field, wantType := rule[0], rule[1]
		if authType == wantType && !set(field) {
			return fmt.Errorf("auth: %s is required with type %q", field, authType)
		}
		if authType != wantType && set(field) {
			return fmt.Errorf("auth: %s is only valid with type %q", field, wantType)
		}
	}
	if authType == client.MCPAuthTypeConnector && writeonly.IsSet(d, "client_id") {
		return fmt.Errorf("auth: type %q takes no client_id, since a connector may send the "+
			"Authorization header OAuth needs", authType)
	}
	// OAuth sends its token in Authorization too, so only one of them can.
	if authType != client.MCPAuthTypeHeader && writeonly.IsSet(d, "client_id") {
		return fmt.Errorf("auth: type %q sets the Authorization header, which OAuth needs "+
			"for client_id; use type %q instead", authType, client.MCPAuthTypeHeader)
	}
	return nil
}

func validateAuthType(d *schema.ResourceDiff, appCatalogID string, shape entryShape) error {
	if !d.NewValueKnown("auth") {
		return nil
	}
	if len(d.Get("auth").([]any)) == 0 {
		if shape.authRequired {
			return fmt.Errorf("auth: %q takes no OAuth, so an auth block is required (type %s)",
				appCatalogID, strings.Join(shape.authTypes, " or "))
		}
		return nil
	}
	if !d.NewValueKnown("auth.0.type") {
		return nil
	}
	authType := d.Get("auth.0.type").(string)
	if !slices.Contains(shape.authTypes, authType) {
		if len(shape.authTypes) == 0 {
			return fmt.Errorf("auth: %q takes no auth block", appCatalogID)
		}
		return fmt.Errorf("auth: %q takes type %s, not %q",
			appCatalogID, strings.Join(shape.authTypes, " or "), authType)
	}
	return nil
}

func authPrivilegesSet(d *schema.ResourceDiff) bool {
	ids, known := configuredPrivilegeIDs(d)
	return !known || len(ids) > 0
}

func configuredPrivilegeIDs(d *schema.ResourceDiff) ([]string, bool) {
	raw := d.GetRawConfig()
	if raw.IsNull() {
		return nil, true
	}
	if !raw.IsKnown() {
		return nil, false
	}
	blocks := raw.GetAttr("auth")
	if !blocks.IsKnown() {
		return nil, false
	}
	if blocks.IsNull() || blocks.LengthInt() == 0 {
		return nil, true
	}
	block := blocks.Index(cty.NumberIntVal(0))
	if !block.IsKnown() {
		return nil, false
	}
	if block.IsNull() {
		return nil, true
	}
	list := block.GetAttr("access_privilege_ids")
	if !list.IsWhollyKnown() {
		return nil, false
	}
	if list.IsNull() {
		return nil, true
	}
	var ids []string
	for it := list.ElementIterator(); it.Next(); {
		if _, v := it.Element(); !v.IsNull() {
			ids = append(ids, v.AsString())
		}
	}
	return ids, true
}

func validateConnectorAuth(d *schema.ResourceDiff, set func(string) bool, privileges bool) error {
	switch {
	case set("secret") || set("secret_wo") || set("secret_wo_version"):
		return fmt.Errorf("auth: type %q takes no secret, Hush issues it from the access credential",
			client.MCPAuthTypeConnector)
	case !set("access_credential_id"):
		return fmt.Errorf("auth: access_credential_id is required with type %q", client.MCPAuthTypeConnector)
	case !privileges:
		return fmt.Errorf("auth: access_privilege_ids is required with type %q", client.MCPAuthTypeConnector)
	}
	if d.NewValueKnown("deployment_ids") && d.Get("deployment_ids").(*schema.Set).Len() > 1 {
		return fmt.Errorf("deployment_ids: an application with auth type %q is placed on one deployment",
			client.MCPAuthTypeConnector)
	}
	return nil
}

func validateConnector(
	ctx context.Context, d *schema.ResourceDiff, c *client.Client, appCatalogID string, connectorTypes []string,
) error {
	if !d.NewValueKnown("auth") || len(d.Get("auth").([]any)) == 0 ||
		!d.NewValueKnown("auth.0.type") || d.Get("auth.0.type") != client.MCPAuthTypeConnector {
		return nil
	}
	credentialType := ""
	if id := d.Get("auth.0.access_credential_id").(string); d.NewValueKnown("auth.0.access_credential_id") && id != "" {
		cred, err := client.GetAccessCredential(ctx, c, id)
		if missing(err) {
			return fmt.Errorf("auth: no access credential %q", id)
		}
		if err == nil {
			if err := validateConnectorCredential(d, id, cred, appCatalogID, connectorTypes); err != nil {
				return err
			}
			credentialType = string(cred.Type)
		}
	}
	ids, known := configuredPrivilegeIDs(d)
	if !known {
		return nil
	}
	for _, id := range ids {
		privilege, err := client.GetAccessPrivilege(ctx, c, id)
		if missing(err) {
			return fmt.Errorf("auth: no access privilege %q", id)
		}
		if err == nil && credentialType != "" && privilege.Type != credentialType {
			return fmt.Errorf("auth: access privilege %q is of type %q, and the access credential of type %q",
				id, privilege.Type, credentialType)
		}
	}
	return nil
}

func validateConnectorCredential(
	d *schema.ResourceDiff, id string, cred *client.AccessCredential, appCatalogID string, connectorTypes []string,
) error {
	if len(connectorTypes) > 0 && !slices.Contains(connectorTypes, string(cred.Type)) {
		return fmt.Errorf("auth: access credential %q is of type %q, and %q takes %s",
			id, cred.Type, appCatalogID, strings.Join(connectorTypes, " or "))
	}
	if !d.NewValueKnown("deployment_ids") {
		return nil
	}
	for _, v := range d.Get("deployment_ids").(*schema.Set).List() {
		if deployment, _ := v.(string); deployment != "" && !slices.Contains(cred.DeploymentIDs, deployment) {
			return fmt.Errorf("auth: access credential %q does not serve deployment %q", id, deployment)
		}
	}
	return nil
}

func missing(err error) bool {
	return client.IsNotFoundError(err) || client.IsValidationError(err)
}

func forceNewOnAuthChange(d *schema.ResourceDiff) error {
	if d.Id() == "" {
		return nil
	}
	old, new := d.GetChange("auth")
	before, after := len(old.([]any)), len(new.([]any))
	moved := d.NewValueKnown("auth.0.type") && connectorAuth(old) != connectorAuth(new)
	switch {
	case before > 0 && after == 0, moved && before == 0:
		return d.ForceNew("auth")
	case moved:
		return d.ForceNew("auth.0.type")
	}
	return nil
}

func connectorAuth(v any) bool {
	blocks := v.([]any)
	if len(blocks) == 0 || blocks[0] == nil {
		return false
	}
	return blocks[0].(map[string]any)["type"] == client.MCPAuthTypeConnector
}
