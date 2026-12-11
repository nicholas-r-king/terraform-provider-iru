// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Iru strips trailing line endings; any other whitespace change is drift.
func scriptValue(remote string, prior types.String) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && (remote == prior.ValueString() || remote == strings.TrimRight(prior.ValueString(), "\r\n")) {
		return prior
	}
	return types.StringValue(remote)
}
