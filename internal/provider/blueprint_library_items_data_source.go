// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/nicholas-r-king/terraform-provider-iru/internal/client"
)

type BlueprintLibraryItemsDataSource struct{ client *client.Client }
type blueprintLibraryItemsModel struct {
	ID             types.String `tfsdk:"id"`
	BlueprintID    types.String `tfsdk:"blueprint_id"`
	BlueprintName  types.String `tfsdk:"blueprint_name"`
	BlueprintType  types.String `tfsdk:"blueprint_type"`
	LibraryItems   types.List   `tfsdk:"library_items"`
	LibraryItemIDs types.Set    `tfsdk:"library_item_ids"`
}
type blueprintLibraryItemModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

var blueprintLibraryItemAttrTypes = map[string]attr.Type{"id": types.StringType, "name": types.StringType}

func NewBlueprintLibraryItemsDataSource() datasource.DataSource {
	return &BlueprintLibraryItemsDataSource{}
}
func (*BlueprintLibraryItemsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_blueprint_library_items"
}
func (*BlueprintLibraryItemsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Lists the complete flattened Library Item membership of one Blueprint, classic or Assignment Map, by exact UUID. Read-only: it reports which Library Items the Blueprint contains, not where they sit in an Assignment Map or under which conditions. Results are complete, bounded and sorted by Library Item UUID.", Attributes: map[string]schema.Attribute{
		"id":             schema.StringAttribute{Computed: true, MarkdownDescription: "Blueprint UUID, lowercase."},
		"blueprint_id":   schema.StringAttribute{Required: true, MarkdownDescription: "Exact Blueprint UUID. Names are not accepted."},
		"blueprint_name": schema.StringAttribute{Computed: true, MarkdownDescription: "Blueprint name."},
		"blueprint_type": schema.StringAttribute{Computed: true, MarkdownDescription: "Blueprint type as Iru reports it, such as map or classic."},
		"library_items": schema.ListNestedAttribute{Computed: true, MarkdownDescription: "Library Item identity projection, sorted by UUID. Excludes content, status and Assignment Map node placement.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"id":   schema.StringAttribute{Computed: true, MarkdownDescription: "Library Item UUID, lowercase."},
			"name": schema.StringAttribute{Computed: true, MarkdownDescription: "Library Item name."},
		}}},
		"library_item_ids": schema.SetAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "The same Library Item UUIDs as a set, for comparison against an expected membership."},
	}}
}
func (r *BlueprintLibraryItemsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok || c == nil {
		resp.Diagnostics.AddError("Unexpected Iru client type", "Could not configure the Blueprint Library Item membership lookup.")
		return
	}
	r.client = c
}
func (*BlueprintLibraryItemsDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("blueprint_id"), &id)...)
	if !resp.Diagnostics.HasError() && !id.IsUnknown() && !id.IsNull() && !client.ValidID(id.ValueString()) {
		resp.Diagnostics.AddAttributeError(path.Root("blueprint_id"), "Invalid Blueprint UUID", "Supply the exact Blueprint UUID, not a name, URL or partial ID.")
	}
}
func (r *BlueprintLibraryItemsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Iru client unavailable", "Configure the provider before reading Blueprint Library Items.")
		return
	}
	var config blueprintLibraryItemsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.BlueprintID.IsUnknown() {
		return
	}
	blueprintID := strings.ToLower(config.BlueprintID.ValueString())
	bp, err := r.client.GetBlueprint(ctx, blueprintID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Iru Blueprint", err.Error())
		return
	}
	items, err := r.client.ListBlueprintLibraryItems(ctx, blueprintID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Iru Blueprint Library Items", err.Error())
		return
	}
	values := make([]blueprintLibraryItemModel, 0, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		values = append(values, blueprintLibraryItemModel{ID: types.StringValue(item.ID), Name: types.StringValue(item.Name)})
		ids = append(ids, item.ID)
	}
	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: blueprintLibraryItemAttrTypes}, values)
	resp.Diagnostics.Append(diags...)
	set, diags := types.SetValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, blueprintLibraryItemsModel{
		ID:             types.StringValue(bp.ID),
		BlueprintID:    config.BlueprintID,
		BlueprintName:  types.StringValue(bp.Name),
		BlueprintType:  types.StringValue(bp.Type),
		LibraryItems:   list,
		LibraryItemIDs: set,
	})...)
}
