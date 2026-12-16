// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/tf/pluginsdk"
)

// This file is intended to provide a transition from Plugin SDKv1 to Plugin SDKv2
// without introducing a merge conflict into every PR.

type TestStep = resource.TestStep

type TestCheckFunc = resource.TestCheckFunc

func ComposeTestCheckFunc(fs ...resource.TestCheckFunc) pluginsdk.TestCheckFunc {
	return resource.ComposeTestCheckFunc(fs...)
}

func ComposeAggregateTestCheckFunc(fs ...resource.TestCheckFunc) pluginsdk.TestCheckFunc {
	return resource.ComposeAggregateTestCheckFunc(fs...)
}

// @tombuildsstuff:
// Below this point are convenience methods which exist to allow existing code
// to compile. Whilst these are not initially deprecated, they will be in the
// future - this is done to allow a gradual transition path for existing PR's.
