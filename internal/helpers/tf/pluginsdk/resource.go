// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package pluginsdk

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// This file is intended to provide a transition from Plugin SDKv1 to Plugin SDKv2
// without introducing a merge conflict into every PR.

type (
	Resource           = schema.Resource
	ResourceData       = schema.ResourceData
	ResourceDiff       = schema.ResourceDiff
	StateUpgrader      = schema.StateUpgrader
	SchemaValidateFunc = func(any, string) ([]string, []error)
)

type (
	ReadContextFunc = schema.ReadContextFunc
)

type (
	StateChangeConf = retry.StateChangeConf
)
