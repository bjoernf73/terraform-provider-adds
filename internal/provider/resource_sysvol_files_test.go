package provider

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestSysvolFilesModifyPlan(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name        string
		constructor func() resource.Resource
		source      string
		path        bool
	}{
		{"netlogon", NewNetlogonFilesResource, "netlogon", true},
		{"administrative templates", NewAdministrativeTemplatesResource, "policy_definitions", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			instance := tc.constructor()
			var schemaResp resource.SchemaResponse
			instance.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			values := map[string]attr.Value{
				"id":            types.StringUnknown(),
				"source_path":   types.StringValue(filepath.Join("..", "..", "test", "e2e", "sysvol", tc.source)),
				"content_hash":  types.StringUnknown(),
				"managed_paths": types.SetUnknown(types.StringType),
			}
			if tc.path {
				values["path"] = types.StringValue("test")
			}
			attributeTypes := make(map[string]attr.Type, len(values))
			for name, value := range values {
				attributeTypes[name] = value.Type(ctx)
			}
			object, diags := types.ObjectValue(attributeTypes, values)
			if diags.HasError() {
				t.Fatal(diags)
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := plan.Set(ctx, object); diags.HasError() {
				t.Fatal(diags)
			}
			response := resource.ModifyPlanResponse{Plan: plan}
			modifier, ok := instance.(resource.ResourceWithModifyPlan)
			if !ok {
				t.Fatal("resource does not implement ModifyPlan")
			}
			destroyPlan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
			destroyResponse := resource.ModifyPlanResponse{Plan: destroyPlan}
			modifier.ModifyPlan(ctx, resource.ModifyPlanRequest{Plan: destroyPlan}, &destroyResponse)
			if destroyResponse.Diagnostics.HasError() || !destroyResponse.Plan.Raw.IsNull() {
				t.Fatalf("destroy plan: %v, diagnostics: %v", destroyResponse.Plan.Raw, destroyResponse.Diagnostics)
			}
			modifier.ModifyPlan(ctx, resource.ModifyPlanRequest{Plan: plan}, &response)
			if response.Diagnostics.HasError() {
				t.Fatal(response.Diagnostics)
			}
			var hash types.String
			if diags := response.Plan.GetAttribute(ctx, path.Root("content_hash"), &hash); diags.HasError() || hash.IsUnknown() || hash.IsNull() {
				t.Fatalf("content hash: %v, diagnostics: %v", hash, diags)
			}
			files, ok := instance.(*sysvolFilesResource)
			if !ok {
				t.Fatal("unexpected SYSVOL resource type")
			}
			var model sysvolFilesResourceModel
			if diags := files.getData(ctx, &response.Plan, &model); diags.HasError() {
				t.Fatal(diags)
			}
			model.ID = types.StringValue("test-id")
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := files.setData(ctx, &state, &model); diags.HasError() {
				t.Fatal(diags)
			}
			var restored sysvolFilesResourceModel
			if diags := files.getData(ctx, &state, &restored); diags.HasError() {
				t.Fatal(diags)
			}
			if restored.ID.ValueString() != "test-id" || restored.ContentHash.ValueString() != hash.ValueString() {
				t.Fatalf("state did not preserve ID and content hash: %+v", restored)
			}
			if tc.path && restored.Path.ValueString() != "test" {
				t.Fatalf("NETLOGON path not preserved: %v", restored.Path)
			}
			if !tc.path && !restored.Path.IsNull() {
				t.Fatalf("administrative templates unexpectedly have a path: %v", restored.Path)
			}
		})
	}
}
