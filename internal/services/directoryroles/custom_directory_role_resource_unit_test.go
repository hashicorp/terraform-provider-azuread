// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryroles

import (
	"maps"
	"testing"

	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/tf/pluginsdk"
)

func TestCustomDirectoryRoleResourceVersionSchema(t *testing.T) {
	version := customDirectoryRoleResource().Schema["version"]

	if version.Required {
		t.Error("version should not be Required")
	}
	if !version.Optional {
		t.Error("version should be Optional")
	}
	if !version.Computed {
		t.Error("version should be Computed")
	}
}

func TestCustomDirectoryRoleResourceExpandVersion(t *testing.T) {
	// Create and Update both send the payload returned by expandCustomDirectoryRole
	testCases := []struct {
		name     string
		raw      map[string]any
		wantNull bool
		want     string
	}{
		{name: "absent", wantNull: true},
		{name: "empty", raw: map[string]any{"version": ""}, wantNull: true},
		{name: "set", raw: map[string]any{"version": "1.0"}, want: "1.0"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			raw := map[string]any{
				"display_name": "example",
				"enabled":      true,
				"permissions": []any{
					map[string]any{"allowed_resource_actions": []any{"microsoft.directory/applications/standard/read"}},
				},
			}
			maps.Copy(raw, testCase.raw)

			version := expandCustomDirectoryRole(pluginsdk.TestResourceDataRaw(t, customDirectoryRoleResource().Schema, raw)).Version

			if version.IsNull() != testCase.wantNull {
				t.Errorf("Version.IsNull() = %t, want %t", version.IsNull(), testCase.wantNull)
			}
			if got := version.GetOrZero(); got != testCase.want {
				t.Errorf("Version.GetOrZero() = %q, want %q", got, testCase.want)
			}
		})
	}
}
