package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/bjoernf73/terraform-provider-adds/internal/ad"
	"github.com/bjoernf73/terraform-provider-adds/internal/client"
)

var (
	_ resource.Resource                = &groupMembersResource{}
	_ resource.ResourceWithConfigure   = &groupMembersResource{}
	_ resource.ResourceWithImportState = &groupMembersResource{}
)

func NewGroupMembersResource() resource.Resource { return &groupMembersResource{} }

type groupMembersResource struct {
	client *client.Client
}

type groupMembersResourceModel struct {
	ID      types.String `tfsdk:"id"`
	Group   types.String `tfsdk:"group"`
	GroupDN types.String `tfsdk:"group_dn"`
	Members types.Set    `tfsdk:"members"`
}

func (r *groupMembersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_group_members"
}

func (r *groupMembersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages all direct members in an Active Directory group's `member` attribute. Primary-group membership is not included. This resource is **authoritative**: members not listed in `members` are removed. Deleting the resource removes all direct members. Do not combine it with `adds_group_member` or another `adds_group_members` resource for the same group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "The group's objectGUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"group": schema.StringAttribute{
				Required: true, MarkdownDescription: "Group to manage. Accepts a distinguished name, objectGUID, SID, `DOMAIN\\name` or sAMAccountName.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"group_dn": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Distinguished name of the group.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"members": schema.SetAttribute{
				Required: true, ElementType: types.StringType,
				MarkdownDescription: "Complete set of direct members. Each accepts a distinguished name, objectGUID, SID, `DOMAIN\\name` or sAMAccountName. An empty set removes all direct members. Each identity must resolve to a different object.",
			},
		},
	}
}

func (r *groupMembersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	addsClient, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = addsClient
}

func (r *groupMembersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan groupMembersResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if !resp.Diagnostics.HasError() {
		r.ensureAndSet(ctx, plan, &resp.State, &resp.Diagnostics)
	}
}

func (r *groupMembersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan groupMembersResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if !resp.Diagnostics.HasError() {
		r.ensureAndSet(ctx, plan, &resp.State, &resp.Diagnostics)
	}
}

func (r *groupMembersResource) ensureAndSet(ctx context.Context, plan groupMembersResourceModel, state *tfsdk.State, diags *diag.Diagnostics) {
	var members []string
	diags.Append(plan.Members.ElementsAs(ctx, &members, false)...)
	if diags.HasError() {
		return
	}
	result, err := ad.EnsureGroupMembers(ctx, r.client, plan.Group.ValueString(), members)
	if err != nil {
		diags.AddError("Unable to set group members", err.Error())
		return
	}
	plan.ID = types.StringValue(result.GroupGUID)
	plan.GroupDN = types.StringValue(result.GroupDN)
	diags.Append(state.Set(ctx, &plan)...)
}

func (r *groupMembersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state groupMembersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var members []string
	if !state.Members.IsNull() && !state.Members.IsUnknown() {
		resp.Diagnostics.Append(state.Members.ElementsAs(ctx, &members, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	result, err := ad.ReadGroupMembers(ctx, r.client, state.ID.ValueString(), members)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read group members", err.Error())
		return
	}
	if !result.Exists {
		resp.State.RemoveResource(ctx)
		return
	}
	state.ID = types.StringValue(result.GroupGUID)
	state.GroupDN = types.StringValue(result.GroupDN)
	state.Members, resp.Diagnostics = types.SetValueFrom(ctx, types.StringType, result.Members)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}

func (r *groupMembersResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state groupMembersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := ad.DeleteGroupMembers(ctx, r.client, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Unable to delete group members", err.Error())
	}
}

func (r *groupMembersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resource.ImportStatePassthroughID(ctx, path.Root("group"), req, resp)
}
