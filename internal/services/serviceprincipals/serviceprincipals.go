// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package serviceprincipals

import (
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/common-types/stable"
	"github.com/hashicorp/go-azure-sdk/sdk/nullable"
)

func expandSamlSingleSignOn(in []any) *stable.SamlSingleSignOnSettings {
	result := stable.SamlSingleSignOnSettings{}
	if len(in) == 0 || in[0] == nil {
		return &result
	}

	samlSingleSignOnSettings := in[0].(map[string]any)

	result.RelayState = nullable.Value(samlSingleSignOnSettings["relay_state"].(string))

	return &result
}

func flattenSamlSingleSignOn(in *stable.SamlSingleSignOnSettings) []map[string]any {
	if in == nil {
		return []map[string]any{}
	}

	return []map[string]any{{
		"relay_state": in.RelayState.GetOrZero(),
	}}
}
