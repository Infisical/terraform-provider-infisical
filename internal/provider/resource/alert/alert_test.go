package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func alertSchema(t *testing.T) schema.Schema {
	t.Helper()

	resp := &resource.SchemaResponse{}
	(&alertResource{}).Schema(context.Background(), resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics = %v", resp.Diagnostics)
	}
	return resp.Schema
}

// alertObject renders a model the way Terraform holds it, so a plan or state built from it goes
// through the same conversion the framework does at runtime.
func alertObject(t *testing.T, s schema.Schema, model alertResourceModel) attr.Value {
	t.Helper()

	var value attr.Value
	if diags := tfsdk.ValueFrom(context.Background(), model, s.Type(), &value); diags.HasError() {
		t.Fatalf("converting the model to its schema type: %v", diags)
	}
	return value
}

func alertPlan(t *testing.T, s schema.Schema, model alertResourceModel) tfsdk.Plan {
	t.Helper()

	raw, err := alertObject(t, s, model).ToTerraformValue(context.Background())
	if err != nil {
		t.Fatalf("converting the model to a raw value: %v", err)
	}
	return tfsdk.Plan{Raw: raw, Schema: s}
}

func alertState(t *testing.T, s schema.Schema, model alertResourceModel) tfsdk.State {
	t.Helper()

	plan := alertPlan(t, s, model)
	return tfsdk.State{Raw: plan.Raw, Schema: s}
}

func alertConfig(t *testing.T, s schema.Schema, model alertResourceModel) tfsdk.Config {
	t.Helper()

	plan := alertPlan(t, s, model)
	return tfsdk.Config{Raw: plan.Raw, Schema: s}
}

func alertModel(t *testing.T, channels map[string]alertChannelModel) alertResourceModel {
	t.Helper()

	return alertResourceModel{
		ID:           types.StringValue("alert-1"),
		ResourceType: types.StringValue(alertResourceTypeIdentityAuthentication),
		ResourceID:   types.StringValue("identity-1"),
		ProjectID:    types.StringNull(),
		OrgID:        types.StringValue("org-1"),
		Name:         types.StringValue("Credentials expiring"),
		Description:  types.StringNull(),
		Enabled:      types.BoolValue(true),
		EventType:    newAlertEventTypeValue("expiry"),
		Condition:    conditionWithDays(30),
		Channels:     channels,
	}
}

func conditionWithDays(days int64) *alertConditionModel {
	condition := emptyCondition()
	condition.AlertBeforeDays = types.Int64Value(days)
	return condition
}

func modifiedChannels(t *testing.T, plan tfsdk.Plan, state tfsdk.State) map[string]alertChannelModel {
	t.Helper()

	ctx := context.Background()
	resp := &resource.ModifyPlanResponse{Plan: plan}
	(&alertResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{Plan: plan, State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan() diagnostics = %v", resp.Diagnostics)
	}

	var modified alertResourceModel
	if diags := resp.Plan.Get(ctx, &modified); diags.HasError() {
		t.Fatalf("reading the modified plan: %v", diags)
	}
	return modified.Channels
}

// Infisical replaces a channel whose type changed, so the ID Terraform carried into the plan cannot
// survive the apply and has to be planned as unknown. Otherwise the apply fails on an inconsistent
// result for an alert that was in fact written.
func TestModifyPlanUnknownsIDOfRetypedChannel(t *testing.T) {
	s := alertSchema(t)

	stored := alertModel(t, map[string]alertChannelModel{
		"on_call": {
			ID:      types.StringValue("channel-1"),
			Name:    types.StringValue("On-call"),
			Enabled: types.BoolValue(true),
			Slack:   &alertSlackChannelModel{WebhookURL: types.StringValue("https://hooks.slack.com/services/abc")},
		},
		"security_team": {
			ID:      types.StringValue("channel-2"),
			Name:    types.StringValue("Security team"),
			Enabled: types.BoolValue(true),
			Email:   emailChannel(t, alertChannelRecipientModel{Type: types.StringValue(AlertRecipientTypeUser), ID: types.StringValue("user-1")}),
		},
	})

	// The plan Terraform proposes keeps the stored ID for both keys, even the one that swapped block.
	planned := alertModel(t, map[string]alertChannelModel{
		"on_call": {
			ID:        types.StringValue("channel-1"),
			Name:      types.StringValue("On-call"),
			Enabled:   types.BoolValue(true),
			PagerDuty: &alertPagerDutyChannelModel{IntegrationKey: types.StringValue("00000000000000000000000000000000")},
		},
		"security_team": {
			ID:      types.StringValue("channel-2"),
			Name:    types.StringValue("Security team"),
			Enabled: types.BoolValue(true),
			Email:   emailChannel(t, alertChannelRecipientModel{Type: types.StringValue(AlertRecipientTypeUser), ID: types.StringValue("user-2")}),
		},
	})

	channels := modifiedChannels(t, alertPlan(t, s, planned), alertState(t, s, stored))

	if !channels["on_call"].ID.IsUnknown() {
		t.Errorf("retyped channel ID = %v, want it unknown so the apply can write the replacement's ID", channels["on_call"].ID)
	}
	// An edited channel of the same type is updated in place, so it keeps the ID it already has.
	if got := channels["security_team"].ID.ValueString(); got != "channel-2" {
		t.Errorf("edited channel ID = %q, want channel-2 kept", got)
	}
}

// A channel that only changed its settings is updated in place, so nothing about its ID may move.
func TestModifyPlanKeepsIDOfEditedChannel(t *testing.T) {
	s := alertSchema(t)

	slack := func(url string) map[string]alertChannelModel {
		return map[string]alertChannelModel{"platform_slack": {
			ID:      types.StringValue("channel-1"),
			Name:    types.StringValue("Platform Slack"),
			Enabled: types.BoolValue(true),
			Slack:   &alertSlackChannelModel{WebhookURL: types.StringValue(url)},
		}}
	}

	channels := modifiedChannels(t,
		alertPlan(t, s, alertModel(t, slack("https://hooks.slack.com/services/xyz"))),
		alertState(t, s, alertModel(t, slack("https://hooks.slack.com/services/abc"))),
	)

	if got := channels["platform_slack"].ID.ValueString(); got != "channel-1" {
		t.Errorf("edited channel ID = %q, want channel-1 kept", got)
	}
}

// A channel whose ID never made it into state cannot be updated in place, so the replacement's ID has
// to be planned as unknown just like a retyped channel's.
func TestModifyPlanUnknownsIDOfChannelWithoutOne(t *testing.T) {
	s := alertSchema(t)

	channel := func(id types.String) map[string]alertChannelModel {
		return map[string]alertChannelModel{"platform_slack": {
			ID:      id,
			Name:    types.StringValue("Platform Slack"),
			Enabled: types.BoolValue(true),
			Slack:   &alertSlackChannelModel{WebhookURL: types.StringValue("https://hooks.slack.com/services/abc")},
		}}
	}

	channels := modifiedChannels(t,
		alertPlan(t, s, alertModel(t, channel(types.StringNull()))),
		alertState(t, s, alertModel(t, channel(types.StringNull()))),
	)

	if !channels["platform_slack"].ID.IsUnknown() {
		t.Errorf("channel ID = %v, want it unknown so the apply can write the replacement's ID", channels["platform_slack"].ID)
	}
}

// A renamed channel is the same channel under the same key, so it is updated in place and keeps its ID.
func TestModifyPlanKeepsIDOfRenamedChannel(t *testing.T) {
	s := alertSchema(t)

	slack := func(name string) map[string]alertChannelModel {
		return map[string]alertChannelModel{"platform_slack": {
			ID:      types.StringValue("channel-1"),
			Name:    types.StringValue(name),
			Enabled: types.BoolValue(true),
			Slack:   &alertSlackChannelModel{WebhookURL: types.StringValue("https://hooks.slack.com/services/abc")},
		}}
	}

	channels := modifiedChannels(t,
		alertPlan(t, s, alertModel(t, slack("Platform alerts"))),
		alertState(t, s, alertModel(t, slack("Platform Slack"))),
	)

	if got := channels["platform_slack"].ID.ValueString(); got != "channel-1" {
		t.Errorf("renamed channel ID = %q, want channel-1 kept", got)
	}
}

// A rekeyed channel is a new map key that never had an ID. UseStateForUnknown reads the state at a
// key that is not there and plans the ID as null rather than leaving it unknown, so ModifyPlan has to
// correct it.
func TestModifyPlanUnknownsIDOfRekeyedChannel(t *testing.T) {
	s := alertSchema(t)

	stored := alertModel(t, map[string]alertChannelModel{"platform_slack": {
		ID:      types.StringValue("channel-1"),
		Name:    types.StringValue("Platform Slack"),
		Enabled: types.BoolValue(true),
		Slack:   &alertSlackChannelModel{WebhookURL: types.StringValue("https://hooks.slack.com/services/abc")},
	}})

	planned := alertModel(t, map[string]alertChannelModel{"platform_alerts": {
		ID:      types.StringNull(),
		Name:    types.StringValue("Platform Slack"),
		Enabled: types.BoolValue(true),
		Slack:   &alertSlackChannelModel{WebhookURL: types.StringValue("https://hooks.slack.com/services/abc")},
	}})

	channels := modifiedChannels(t, alertPlan(t, s, planned), alertState(t, s, stored))

	if !channels["platform_alerts"].ID.IsUnknown() {
		t.Errorf("rekeyed channel ID = %v, want it unknown", channels["platform_alerts"].ID)
	}
}

// Adding a channel to an alert that already has one leaves the stored channel alone and plans the new
// key's ID as unknown, so the apply can write the ID Infisical assigns the channel it creates.
func TestModifyPlanUnknownsIDOfAddedChannel(t *testing.T) {
	s := alertSchema(t)

	first := alertChannelModel{
		ID:      types.StringValue("channel-1"),
		Name:    types.StringValue("First"),
		Enabled: types.BoolValue(true),
		Webhook: &alertWebhookChannelModel{URL: types.StringValue("https://example.com/first"), SigningSecret: types.StringNull()},
	}

	stored := alertModel(t, map[string]alertChannelModel{"first": first})

	planned := alertModel(t, map[string]alertChannelModel{
		"first": first,
		"second": {
			// The state has no "second" key, so UseStateForUnknown plans its ID as null.
			ID:      types.StringNull(),
			Name:    types.StringValue("Second"),
			Enabled: types.BoolValue(true),
			Webhook: &alertWebhookChannelModel{URL: types.StringValue("https://example.com/second"), SigningSecret: types.StringNull()},
		},
	})

	channels := modifiedChannels(t, alertPlan(t, s, planned), alertState(t, s, stored))

	if !channels["second"].ID.IsUnknown() {
		t.Errorf("added channel ID = %v, want it unknown so the apply can write the created channel's ID", channels["second"].ID)
	}
	// The channel that was already there is untouched, so it keeps the ID it has and stays out of the diff.
	if got := channels["first"].ID.ValueString(); got != "channel-1" {
		t.Errorf("existing channel ID = %q, want channel-1 kept", got)
	}
}

// There is no stored state to carry an ID over from on create, so the plan is left as it is.
func TestModifyPlanOnCreate(t *testing.T) {
	s := alertSchema(t)

	planned := alertModel(t, map[string]alertChannelModel{"on_call": {
		ID:        types.StringUnknown(),
		Name:      types.StringValue("On-call"),
		Enabled:   types.BoolValue(true),
		PagerDuty: &alertPagerDutyChannelModel{IntegrationKey: types.StringValue("00000000000000000000000000000000")},
	}})

	channels := modifiedChannels(t, alertPlan(t, s, planned), tfsdk.State{Schema: s})

	if !channels["on_call"].ID.IsUnknown() {
		t.Errorf("channel ID = %v, want it left unknown", channels["on_call"].ID)
	}
}

func TestModifyPlanKeepsAnEditedConditionInPlace(t *testing.T) {
	s := alertSchema(t)

	alert := func(alertBeforeDays int64) alertResourceModel {
		model := alertModel(t, map[string]alertChannelModel{"platform_slack": {
			ID:      types.StringValue("channel-1"),
			Name:    types.StringValue("Platform Slack"),
			Enabled: types.BoolValue(true),
			Slack:   &alertSlackChannelModel{WebhookURL: types.StringValue("https://hooks.slack.com/services/abc")},
		}})
		model.Condition.AlertBeforeDays = types.Int64Value(alertBeforeDays)
		return model
	}

	ctx := context.Background()
	plan := alertPlan(t, s, alert(7))
	resp := &resource.ModifyPlanResponse{Plan: plan}
	(&alertResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{Plan: plan, State: alertState(t, s, alert(30))}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan() diagnostics = %v", resp.Diagnostics)
	}

	if len(resp.RequiresReplace) != 0 {
		t.Errorf("ModifyPlan() requires replacing %v, want the condition updated in place", resp.RequiresReplace)
	}
}

// An alert firing on an event this version has never heard of cannot be read, and a read is what
// stands between the practitioner and destroying it, so the error has to hand them a way out rather
// than only asking for an upgrade they may not be able to take yet.
func TestSetStateFromAlertOnAnUnknownEvent(t *testing.T) {
	state := alertModel(t, nil)
	diags := (&alertResource{}).setStateFromAlert(context.Background(), &state, infisical.Alert{
		ID:           "alert-1",
		Name:         "Credentials expiring",
		ResourceType: alertResourceTypeIdentityAuthentication,
		EventType:    "identity.authentication.rotation",
	})

	if !diags.HasError() {
		t.Fatal("setStateFromAlert() with an unknown event type: no error, want one")
	}
	if detail := diags.Errors()[0].Detail(); !strings.Contains(detail, alertRefreshEscapeHatch) {
		t.Errorf("error detail = %q, want it to explain how to stop managing the alert", detail)
	}
}

// Replacement follows the event, so the deprecated expiry block, the full event type and the short one
// all have to resolve to the same event, while a different event asks for a new alert.
func TestModifyPlanReplacesOnlyWhenTheEventChanges(t *testing.T) {
	ctx := context.Background()
	s := alertSchema(t)

	newFormat := func(eventType string) alertResourceModel {
		model := alertModel(t, map[string]alertChannelModel{})
		model.EventType = newAlertEventTypeValue(eventType)
		return model
	}
	legacy := alertModel(t, map[string]alertChannelModel{})
	legacy.EventType = newAlertEventTypeValue(alertEventTypeIdentityAuthenticationExpiry)
	legacy.Condition = nil
	legacy.Expiry = &expiryConditionModel{AlertBeforeDays: types.Int64Value(30), DailyReminder: types.BoolValue(false)}

	authMethodChanged := newFormat("auth-method-changed")
	authMethodChanged.Condition = nil

	cases := map[string]struct {
		stored, planned alertResourceModel
		wantReplace     bool
	}{
		"short to full form":          {newFormat("expiry"), newFormat(alertEventTypeIdentityAuthenticationExpiry), false},
		"deprecated expiry migrated":  {legacy, newFormat("expiry"), false},
		"back to the deprecated form": {newFormat("expiry"), legacy, false},
		"another event":               {newFormat("expiry"), authMethodChanged, true},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			plan := alertPlan(t, s, c.planned)
			resp := &resource.ModifyPlanResponse{Plan: plan}
			(&alertResource{}).ModifyPlan(ctx, resource.ModifyPlanRequest{Plan: plan, State: alertState(t, s, c.stored)}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("ModifyPlan() diagnostics = %v", resp.Diagnostics)
			}
			if got := len(resp.RequiresReplace) > 0; got != c.wantReplace {
				t.Errorf("replace = %v, want %v", got, c.wantReplace)
			}
		})
	}
}

func TestChannelTypeFromObject(t *testing.T) {
	s := alertSchema(t)

	channelObject := func(model alertChannelModel) types.Object {
		t.Helper()

		alert, ok := alertObject(t, s, alertModel(t, map[string]alertChannelModel{"channel": model})).(types.Object)
		if !ok {
			t.Fatal("the alert did not convert to an object")
		}

		channels, ok := alert.Attributes()["channels"].(types.Map)
		if !ok {
			t.Fatalf("channels is not a map, got %T", alert.Attributes()["channels"])
		}
		channel, ok := channels.Elements()["channel"].(types.Object)
		if !ok {
			t.Fatalf("channel is not an object, got %T", channels.Elements()["channel"])
		}
		return channel
	}

	cases := map[string]struct {
		channel alertChannelModel
		want    string
	}{
		"email":     {alertChannelModel{Email: emailChannel(t)}, AlertChannelTypeEmail},
		"slack":     {alertChannelModel{Slack: &alertSlackChannelModel{WebhookURL: types.StringNull()}}, AlertChannelTypeSlack},
		"webhook":   {alertChannelModel{Webhook: &alertWebhookChannelModel{URL: types.StringNull(), SigningSecret: types.StringNull()}}, AlertChannelTypeWebhook},
		"pagerduty": {alertChannelModel{PagerDuty: &alertPagerDutyChannelModel{IntegrationKey: types.StringNull()}}, AlertChannelTypePagerDuty},
		"none":      {alertChannelModel{}, ""},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, known := channelTypeFromObject(channelObject(c.channel))
			if !known {
				t.Fatal("channelTypeFromObject() reported an unknown type block, want the type")
			}
			if got != c.want {
				t.Errorf("channelTypeFromObject() = %q, want %q", got, c.want)
			}
		})
	}
}

// A block that is still unknown at plan time cannot be told apart from another type, so the caller
// has to be told rather than shown an empty type.
func TestChannelTypeFromObjectWithUnknownBlock(t *testing.T) {
	attributeTypes := map[string]attr.Type{"id": types.StringType, "enabled": types.BoolType}
	attributes := map[string]attr.Value{"id": types.StringValue("channel-1"), "enabled": types.BoolValue(true)}
	for _, channelType := range alertChannelTypes {
		attributeTypes[channelType] = types.ObjectType{AttrTypes: map[string]attr.Type{}}
		attributes[channelType] = types.ObjectNull(map[string]attr.Type{})
	}
	attributes[AlertChannelTypeSlack] = types.ObjectUnknown(map[string]attr.Type{})

	channel, diags := types.ObjectValue(attributeTypes, attributes)
	if diags.HasError() {
		t.Fatalf("building the channel object: %v", diags)
	}

	if _, known := channelTypeFromObject(channel); known {
		t.Error("channelTypeFromObject() reported a known type for a channel with an unknown block")
	}
}

func TestValidateProjectIDForResourceType(t *testing.T) {
	ctx := context.Background()
	s := alertSchema(t)

	cases := map[string]struct {
		resourceType string
		projectID    types.String
		wantError    bool
	}{
		"application alert with a project":      {alertResourceTypeCertManagerApplication, types.StringValue("project-1"), true},
		"application alert without a project":   {alertResourceTypeCertManagerApplication, types.StringNull(), false},
		"project level identity alert":          {alertResourceTypeIdentityAuthentication, types.StringValue("project-1"), false},
		"sync alert with a project":             {"secret.sync", types.StringValue("project-1"), true},
		"sync alert without a project":          {"secret.sync", types.StringNull(), false},
		"access policy alert with a project":    {alertResourceTypeSecretAccessPolicy, types.StringValue("project-1"), false},
		"access policy alert without a project": {alertResourceTypeSecretAccessPolicy, types.StringNull(), true},
		"change policy alert without a project": {alertResourceTypeSecretChangePolicy, types.StringNull(), true},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			model := alertModel(t, map[string]alertChannelModel{})
			model.ResourceType = types.StringValue(c.resourceType)
			model.ProjectID = c.projectID

			diags := validateAttributesForResourceType(ctx, alertConfig(t, s, model), c.resourceType)
			if diags.HasError() != c.wantError {
				t.Errorf("validateAttributesForResourceType() error = %v, want %v: %v", diags.HasError(), c.wantError, diags)
			}
		})
	}
}

func TestSetStateFromAlertProjectID(t *testing.T) {
	projectID, resourceID := "project-1", "resource-1"

	cases := map[string]struct {
		alert infisical.Alert
		want  types.String
	}{
		"application alert": {
			alert: infisical.Alert{ResourceType: alertResourceTypeCertManagerApplication, EventType: alertEventTypeCertManagerApplicationCertIssuance},
			want:  types.StringNull(),
		},
		"project level identity alert": {
			alert: infisical.Alert{ResourceType: alertResourceTypeIdentityAuthentication, EventType: alertEventTypeIdentityAuthenticationExpiry, Condition: []byte(`{"alertBefore":"30d"}`)},
			want:  types.StringValue(projectID),
		},
		"sync alert": {
			alert: infisical.Alert{ResourceType: "secret.sync", EventType: "secret.sync.failed"},
			want:  types.StringNull(),
		},
		"access policy alert": {
			alert: infisical.Alert{ResourceType: alertResourceTypeSecretAccessPolicy, EventType: alertEventTypeSecretAccessRequested},
			want:  types.StringValue(projectID),
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			c.alert.ID, c.alert.ProjectID, c.alert.ResourceID = "alert-1", &projectID, &resourceID

			var state alertResourceModel
			if diags := (&alertResource{}).setStateFromAlert(context.Background(), &state, c.alert); diags.HasError() {
				t.Fatalf("setStateFromAlert() diagnostics = %v", diags)
			}
			if !state.ProjectID.Equal(c.want) {
				t.Errorf("project_id = %v, want %v", state.ProjectID, c.want)
			}
		})
	}
}

func TestValidateResourceIDForResourceType(t *testing.T) {
	ctx := context.Background()
	s := alertSchema(t)

	cases := map[string]struct {
		resourceType string
		resourceID   types.String
		wantError    bool
	}{
		"application alert on an application":      {alertResourceTypeCertManagerApplication, types.StringValue("app-1"), false},
		"application alert without an application": {alertResourceTypeCertManagerApplication, types.StringNull(), true},
		"product-wide alert":                       {alertResourceTypeCertManager, types.StringNull(), false},
		"product-wide alert bound to a resource":   {alertResourceTypeCertManager, types.StringValue("app-1"), true},
		"signer alert":                             {alertResourceTypeCertManagerSigner, types.StringNull(), false},
		"identity alert without an identity":       {alertResourceTypeIdentityAuthentication, types.StringNull(), true},
		"sync alert on a sync":                     {"secret.sync", types.StringValue("sync-1"), false},
		"sync alert without a sync":                {"secret.sync", types.StringNull(), true},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			model := alertModel(t, map[string]alertChannelModel{})
			model.ResourceType = types.StringValue(c.resourceType)
			model.ResourceID = c.resourceID

			diags := validateAttributesForResourceType(ctx, alertConfig(t, s, model), c.resourceType)
			if diags.HasError() != c.wantError {
				t.Errorf("validation error = %v, want %v: %v", diags.HasError(), c.wantError, diags)
			}
		})
	}
}

func TestValidateConfigWithUnknownValues(t *testing.T) {
	ctx := context.Background()
	s := alertSchema(t)
	channelType := as[types.ObjectType](t, as[types.MapType](t, s.Attributes["channels"].GetType()).ElemType)
	conditionType := as[types.ObjectType](t, s.Attributes["condition"].GetType())

	cases := map[string]struct {
		resourceType string
		path         path.Path
		value        attr.Value
	}{
		"unknown channels on an identity alert": {alertResourceTypeIdentityAuthentication, path.Root("channels"), types.MapUnknown(channelType)},
		"unknown channel on an identity alert": {alertResourceTypeIdentityAuthentication, path.Root("channels"),
			types.MapValueMust(channelType, map[string]attr.Value{"team": types.ObjectUnknown(channelType.AttrTypes)})},
		"unknown condition":  {alertResourceTypeIdentityAuthentication, path.Root("condition"), types.ObjectUnknown(conditionType.AttrTypes)},
		"unknown event_type": {alertResourceTypeIdentityAuthentication, path.Root("event_type"), alertEventTypeValue{StringValue: types.StringUnknown()}},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			model := alertModel(t, map[string]alertChannelModel{})
			model.ResourceType = types.StringValue(c.resourceType)
			if alertResourceTypes[c.resourceType].scopeWide {
				model.ResourceID = types.StringNull()
			}
			plan := alertPlan(t, s, model)
			if diags := plan.SetAttribute(ctx, c.path, c.value); diags.HasError() {
				t.Fatalf("setting %s: %v", c.path, diags)
			}

			config := tfsdk.Config{Raw: plan.Raw, Schema: s}
			diags := validateRecipientTypesForResourceType(ctx, config, c.resourceType)
			diags.Append(validateAlertEvent(ctx, config, c.resourceType)...)
			if diags.HasError() {
				t.Errorf("validation diagnostics = %v, want none while values are unknown", diags)
			}
		})
	}
}

func TestSecretSyncAlertCreateAndRead(t *testing.T) {
	ctx := context.Background()
	s := alertSchema(t)
	model := alertModel(t, map[string]alertChannelModel{"project_admins": {
		Name:    types.StringValue("Project admins"),
		Enabled: types.BoolValue(true),
		Email: emailChannel(t, alertChannelRecipientModel{
			Type: types.StringValue(AlertRecipientTypeProjectAdmins), ID: types.StringValue("project-1"),
		}),
	}})
	model.ResourceType = types.StringValue("secret.sync")
	model.ResourceID = types.StringValue("sync-1")
	model.ID = types.StringUnknown()
	model.OrgID = types.StringUnknown()
	model.Name = types.StringValue("Sync failure")
	model.EventType = newAlertEventTypeValue("failed")
	model.Condition = nil

	// Core's secret-sync-alert-provider resolves the project from the sync and takes no condition.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/alerts":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding the create request: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for field, want := range map[string]any{
				"resourceType": "secret.sync", "resourceId": "sync-1", "eventType": "secret.sync.failed", "enabled": true,
			} {
				if body[field] != want {
					t.Errorf("%s = %v, want %v", field, body[field], want)
				}
			}
			if _, present := body["projectId"]; present || body["condition"] != nil {
				t.Errorf("unexpected projectId or condition in create request: %v", body)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/alerts/alert-1":
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"alert":{
			"id":"alert-1","name":"Sync failure","resourceType":"secret.sync","resourceId":"sync-1",
			"eventType":"secret.sync.failed","condition":null,"enabled":true,"orgId":"org-1","projectId":"project-1",
			"channels":[{"id":"channel-1","name":"Project admins","channelType":"email","enabled":true,
			"config":{},"recipients":[{"principalType":"project-admins","principalId":"project-1"}]}]
		}}`)); err != nil {
			t.Errorf("writing the alert response: %v", err)
		}
	}))
	defer server.Close()

	r := &alertResource{client: &infisical.Client{Config: infisical.Config{HttpClient: resty.New().SetBaseURL(server.URL)}}}
	created := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: alertPlan(t, s, model)}, created)
	if created.Diagnostics.HasError() {
		t.Fatalf("Create() diagnostics = %v", created.Diagnostics)
	}

	read := &resource.ReadResponse{State: created.State}
	r.Read(ctx, resource.ReadRequest{State: created.State}, read)
	if read.Diagnostics.HasError() {
		t.Fatalf("Read() diagnostics = %v", read.Diagnostics)
	}
	var state alertResourceModel
	if diags := read.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("reading alert state: %v", diags)
	}
	if state.ID.ValueString() != "alert-1" || state.ResourceType.ValueString() != "secret.sync" || state.ResourceID.ValueString() != "sync-1" || state.OrgID.ValueString() != "org-1" {
		t.Errorf("unexpected alert state: %+v", state)
	}
	if state.EventType.ValueString() != "secret.sync.failed" || !state.ProjectID.IsNull() || state.Condition != nil {
		t.Errorf("unexpected event, project or condition: %+v", state)
	}
	if state.Channels["project_admins"].ID.ValueString() != "channel-1" {
		t.Errorf("channel did not retain its key and ID: %v", state.Channels)
	}
}

func as[T any](t *testing.T, value any) T {
	t.Helper()

	typed, ok := value.(T)
	if !ok {
		var want T
		t.Fatalf("got %T, want %T", value, want)
	}
	return typed
}

// Core's approval policy alert providers can't work out the project from the policy, so the create request must
// carry projectId, and every read returns it. Their events take no condition.
func TestApprovalPolicyAlertLifecycle(t *testing.T) {
	ctx := context.Background()
	s := alertSchema(t)
	const alertID = "6f1c1f43-2b3e-4a8f-9d5c-1a2b3c4d5e6f"
	const alertJSON = `{"alert":{
		"id":"` + alertID + `","name":"Change requested","resourceType":"secret.change-policy","resourceId":"policy-1",
		"eventType":"secret.change-policy.change-requested","condition":null,"enabled":true,"orgId":"org-1","projectId":"project-1",
		"channels":[{"id":"channel-1","name":"Approvers","channelType":"email","enabled":true,
		"config":{},"recipients":[{"principalType":"approvers","principalId":"project-1"}]}]
	}}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/alerts":
			var body struct {
				ResourceType string          `json:"resourceType"`
				ResourceID   string          `json:"resourceId"`
				ProjectID    string          `json:"projectId"`
				EventType    string          `json:"eventType"`
				Condition    json.RawMessage `json:"condition"`
				Channels     []struct {
					Recipients []struct {
						PrincipalType string `json:"principalType"`
						PrincipalID   string `json:"principalId"`
					} `json:"recipients"`
				} `json:"channels"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding the create request: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body.ResourceType != "secret.change-policy" || body.ResourceID != "policy-1" || body.ProjectID != "project-1" ||
				body.EventType != alertEventTypeSecretChangeRequested || (len(body.Condition) > 0 && string(body.Condition) != "null") {
				t.Errorf("unexpected create request: %+v", body)
			}
			if len(body.Channels) != 1 || len(body.Channels[0].Recipients) != 1 ||
				body.Channels[0].Recipients[0].PrincipalType != AlertRecipientTypeApprovers || body.Channels[0].Recipients[0].PrincipalID != "project-1" {
				t.Errorf("unexpected channels in create request: %+v", body.Channels)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/alerts/"+alertID:
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/alerts/gone":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			if _, err := w.Write([]byte(`{"statusCode":404,"message":"Alert with ID 'gone' not found","error":"NotFound"}`)); err != nil {
				t.Errorf("writing the not found response: %v", err)
			}
			return
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(alertJSON)); err != nil {
			t.Errorf("writing the alert response: %v", err)
		}
	}))
	defer server.Close()
	r := &alertResource{client: &infisical.Client{Config: infisical.Config{HttpClient: resty.New().SetBaseURL(server.URL)}}}

	readState := func(t *testing.T, state tfsdk.State) alertResourceModel {
		t.Helper()
		read := &resource.ReadResponse{State: state}
		r.Read(ctx, resource.ReadRequest{State: state}, read)
		if read.Diagnostics.HasError() {
			t.Fatalf("Read() diagnostics = %v", read.Diagnostics)
		}
		var model alertResourceModel
		if diags := read.State.Get(ctx, &model); diags.HasError() {
			t.Fatalf("reading alert state: %v", diags)
		}
		return model
	}
	checkState := func(t *testing.T, state alertResourceModel, channelKey string) {
		t.Helper()
		if state.ID.ValueString() != alertID || state.ResourceType.ValueString() != "secret.change-policy" ||
			state.ResourceID.ValueString() != "policy-1" || state.ProjectID.ValueString() != "project-1" || state.OrgID.ValueString() != "org-1" {
			t.Errorf("unexpected alert state: %+v", state)
		}
		if state.EventType.ValueString() != alertEventTypeSecretChangeRequested || state.Condition != nil {
			t.Errorf("unexpected event or condition: %+v", state)
		}
		channel, ok := state.Channels[channelKey]
		if !ok || channel.ID.ValueString() != "channel-1" || channel.Email == nil {
			t.Fatalf("channel %q missing or wrong: %v", channelKey, state.Channels)
		}
		var recipients []alertChannelRecipientModel
		if diags := channel.Email.Recipients.ElementsAs(ctx, &recipients, false); diags.HasError() {
			t.Fatalf("reading recipients: %v", diags)
		}
		if len(recipients) != 1 || recipients[0].Type.ValueString() != AlertRecipientTypeApprovers || recipients[0].ID.ValueString() != "project-1" {
			t.Errorf("unexpected recipients: %+v", recipients)
		}
	}

	t.Run("create and read", func(t *testing.T) {
		model := alertModel(t, map[string]alertChannelModel{"approvers": {
			Name:    types.StringValue("Approvers"),
			Enabled: types.BoolValue(true),
			Email: emailChannel(t, alertChannelRecipientModel{
				Type: types.StringValue(AlertRecipientTypeApprovers), ID: types.StringValue("project-1"),
			}),
		}})
		model.ResourceType = types.StringValue(alertResourceTypeSecretChangePolicy)
		model.ResourceID = types.StringValue("policy-1")
		model.ProjectID = types.StringValue("project-1")
		model.ID = types.StringUnknown()
		model.OrgID = types.StringUnknown()
		model.Name = types.StringValue("Change requested")
		model.EventType = newAlertEventTypeValue("change-requested")
		model.Condition = nil

		created := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
		r.Create(ctx, resource.CreateRequest{Plan: alertPlan(t, s, model)}, created)
		if created.Diagnostics.HasError() {
			t.Fatalf("Create() diagnostics = %v", created.Diagnostics)
		}
		state := readState(t, created.State)
		checkState(t, state, "approvers")
		if state.EventType.ValueString() == "change-requested" {
			t.Errorf("event_type kept the short form after a read, want the full event type from the API")
		}
	})

	t.Run("import from the ID alone", func(t *testing.T) {
		imported := &resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
		r.ImportState(ctx, resource.ImportStateRequest{ID: alertID}, imported)
		if imported.Diagnostics.HasError() {
			t.Fatalf("ImportState() diagnostics = %v", imported.Diagnostics)
		}
		// An imported channel is keyed by its name in Infisical.
		checkState(t, readState(t, imported.State), "Approvers")
	})

	t.Run("read of a deleted alert removes it from state", func(t *testing.T) {
		model := alertModel(t, map[string]alertChannelModel{})
		model.ID = types.StringValue("gone")
		read := &resource.ReadResponse{State: alertState(t, s, model)}
		r.Read(ctx, resource.ReadRequest{State: read.State}, read)
		if read.Diagnostics.HasError() || !read.State.Raw.IsNull() {
			t.Errorf("Read() of a deleted alert: diagnostics = %v, state removed = %v, want no error and removed", read.Diagnostics, read.State.Raw.IsNull())
		}
	})

	t.Run("read without an ID removes it from state", func(t *testing.T) {
		model := alertModel(t, map[string]alertChannelModel{})
		model.ID = types.StringValue("")
		read := &resource.ReadResponse{State: alertState(t, s, model)}
		r.Read(ctx, resource.ReadRequest{State: read.State}, read)
		if read.Diagnostics.HasError() || !read.State.Raw.IsNull() {
			t.Errorf("Read() without an ID: diagnostics = %v, state removed = %v, want no error and removed", read.Diagnostics, read.State.Raw.IsNull())
		}
	})
}
