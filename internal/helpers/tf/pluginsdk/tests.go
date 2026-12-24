// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package pluginsdk

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type TestCheckFunc = resource.TestCheckFunc

type InstanceState = terraform.InstanceState

// TestResourceDataRaw builds a ResourceData for the given schema from a raw configuration map.
func TestResourceDataRaw(t *testing.T, resourceSchema map[string]*Schema, raw map[string]any) *ResourceData {
	return schema.TestResourceDataRaw(t, resourceSchema, raw)
}
