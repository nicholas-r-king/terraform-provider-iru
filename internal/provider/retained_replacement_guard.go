// SPDX-License-Identifier: MPL-2.0
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const retainedExistingPlanKey = "iru_retain_existing_v1"

const retainedReplacementFailureDetail = "If this is a replacement failure, a new object may already exist before this DELETE refusal; preserve active/deposed state and reconcile both before retrying. Configure lifecycle prevent_destroy=true and replan to reject tainted replacements in Terraform Core."

// Terraform replans a forced replacement with null prior state but keeps the
// first plan's private data; this marker lets the second pass recognize it.
func blockRetainedReplacement(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, kind, detail string) bool {
	if req.Plan.Raw.IsNull() {
		return false
	}
	if !req.State.Raw.IsNull() {
		if resp.Private != nil {
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, retainedExistingPlanKey, []byte("true"))...)
		}
		return resp.Diagnostics.HasError()
	}
	if req.Private == nil {
		return false
	}
	marker, diags := req.Private.GetKey(ctx, retainedExistingPlanKey)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return true
	}
	if len(marker) != 0 {
		resp.Diagnostics.AddError(kind+" replacement blocked", detail+" Terraform is replanning an existing object as a new create. No replacement create was attempted. Remove the replacement request and retain/import the existing object.")
		return true
	}
	return false
}
