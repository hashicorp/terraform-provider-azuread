// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package identitygovernance_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/common-types/stable"
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/identitygovernance/stable/privilegedaccessgroupeligibilityschedule"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-azuread/internal/acceptance"
	"github.com/hashicorp/terraform-provider-azuread/internal/acceptance/check"
	"github.com/hashicorp/terraform-provider-azuread/internal/clients"
	"github.com/hashicorp/terraform-provider-azuread/internal/services/identitygovernance/helpers"
	"github.com/hashicorp/terraform-provider-azuread/internal/services/identitygovernance/parse"
)

type PrivilegedAccessGroupEligibilityScheduleResource struct{}

func TestAccPrivilegedAccessGroupEligibilitySchedule_member(t *testing.T) {
	data := acceptance.BuildTestData(t, "azuread_privileged_access_group_eligibility_schedule", "member")
	r := PrivilegedAccessGroupEligibilityScheduleResource{}

	endTime := time.Now().AddDate(0, 2, 0).UTC()

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.member(data, endTime),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				// There is a minimum life of 5 minutes for a schedule request to exist.
				// Attempting to delete the request within this time frame will result in
				// a 400 error on destroy, which we can't trap.
				helpers.SleepCheck(5*time.Minute+15*time.Second),
			),
		},
		data.ImportStep(),
	})
}

func TestAccPrivilegedAccessGroupEligibilitySchedule_owner(t *testing.T) {
	data := acceptance.BuildTestData(t, "azuread_privileged_access_group_eligibility_schedule", "owner")
	r := PrivilegedAccessGroupEligibilityScheduleResource{}

	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.owner(data, "P30D", "required"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				// There is a minimum life of 5 minutes for a schedule request to exist.
				// Attempting to delete the request within this time frame will result in
				// a 400 error on destroy, which we can't trap.
				helpers.SleepCheck(5*time.Minute+15*time.Second),
			),
		},
		data.ImportStep(),
		{
			Config: r.owner(data, "P45D", "updated justification"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				helpers.SleepCheck(5*time.Minute+15*time.Second),
			),
		},
		data.ImportStep(),
	})
}

func TestAccPrivilegedAccessGroupEligibilitySchedule_durationToPermanent(t *testing.T) {
	data := acceptance.BuildTestData(t, "azuread_privileged_access_group_eligibility_schedule", "owner")
	r := PrivilegedAccessGroupEligibilityScheduleResource{}

	// Updating from a duration to permanent must send NoExpiration rather than the
	// expiry stored from the previous schedule. If it does not, the API keeps the
	// expiry, permanent_assignment reads back false and the post-apply plan is not empty.
	data.ResourceTest(t, r, []acceptance.TestStep{
		{
			Config: r.owner(data, "P30D", "required"),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				helpers.SleepCheck(5*time.Minute+15*time.Second),
			),
		},
		{
			Config: r.ownerPermanent(data),
			Check: acceptance.ComposeTestCheckFunc(
				check.That(data.ResourceName).ExistsInAzure(r),
				check.That(data.ResourceName).Key("permanent_assignment").HasValue("true"),
				helpers.SleepCheck(5*time.Minute+15*time.Second),
			),
		},
		data.ImportStep(),
	})
}

func (PrivilegedAccessGroupEligibilityScheduleResource) Exists(ctx context.Context, clients *clients.Client, state *terraform.InstanceState) (*bool, error) {
	client := clients.IdentityGovernance.PrivilegedAccessGroupEligibilityScheduleClient

	resourceId, err := parse.ParsePrivilegedAccessGroupScheduleID(state.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse privileged group assignment schedule ID %q: %+v", state.ID, err)
	}

	id := stable.NewIdentityGovernancePrivilegedAccessGroupEligibilityScheduleID(resourceId.ID())

	resp, err := client.GetPrivilegedAccessGroupEligibilitySchedule(ctx, id, privilegedaccessgroupeligibilityschedule.DefaultGetPrivilegedAccessGroupEligibilityScheduleOperationOptions())
	if err != nil {
		if response.WasNotFound(resp.HttpResponse) {
			return pointer.To(false), nil
		}
		return nil, fmt.Errorf("failed to retrieve %s: %v", id, err)
	}

	return pointer.To(true), nil
}

func (PrivilegedAccessGroupEligibilityScheduleResource) member(data acceptance.TestData, endTime time.Time) string {
	return fmt.Sprintf(`
provider "azuread" {}

resource "azuread_group" "pam" {
  display_name     = "acctest Privileged Eligibility %[1]s"
  mail_enabled     = false
  security_enabled = true
}

data "azuread_domains" "test" {
  only_initial = true
}

resource "azuread_user" "member" {
  user_principal_name = "pam-member-%[1]s@${data.azuread_domains.test.domains.0.domain_name}"
  display_name        = "acctest PAM Member %[1]s"
  password            = "%[2]s"
}

resource "azuread_privileged_access_group_eligibility_schedule" "member" {
  group_id        = azuread_group.pam.object_id
  principal_id    = azuread_user.member.object_id
  assignment_type = "member"
  expiration_date = "%[3]s"
  justification   = "required"
}
`, data.RandomString, data.RandomPassword, endTime.Format(time.RFC3339))
}

func (PrivilegedAccessGroupEligibilityScheduleResource) ownerTemplate(data acceptance.TestData) string {
	return fmt.Sprintf(`
provider "azuread" {}

data "azuread_client_config" "current" {}

data "azuread_domains" "test" {
  only_initial = true
}

resource "azuread_user" "manual_owner" {
  user_principal_name = "pam-eligible-owner-manual-%[1]s@${data.azuread_domains.test.domains.0.domain_name}"
  display_name        = "acctest PAM Owner (Manual) %[1]s"
  password            = "%[2]s"
}

resource "azuread_group" "pam" {
  display_name     = "acctest Privileged Eligibility %[1]s"
  mail_enabled     = false
  security_enabled = true

  # Include the current SP as an owner so it has sufficient privileges to
  # delete the group during test clean-up.
  owners = [azuread_user.manual_owner.object_id, data.azuread_client_config.current.object_id]

  lifecycle {
    ignore_changes = [owners]
  }
}

resource "azuread_user" "eligible_owner" {
  user_principal_name = "pam-eligible-owner-eligible-%[1]s@${data.azuread_domains.test.domains.0.domain_name}"
  display_name        = "acctest PAM Owner (Eligible) %[1]s"
  password            = "%[2]s"
}
`, data.RandomString, data.RandomPassword)
}

func (r PrivilegedAccessGroupEligibilityScheduleResource) owner(data acceptance.TestData, duration string, justification string) string {
	return fmt.Sprintf(`
%[1]s

resource "azuread_privileged_access_group_eligibility_schedule" "owner" {
  group_id        = azuread_group.pam.object_id
  principal_id    = azuread_user.eligible_owner.object_id
  assignment_type = "owner"
  duration        = "%[2]s"
  justification   = "%[3]s"
}
`, r.ownerTemplate(data), duration, justification)
}

func (r PrivilegedAccessGroupEligibilityScheduleResource) ownerPermanent(data acceptance.TestData) string {
	return fmt.Sprintf(`
%[1]s

resource "azuread_privileged_access_group_eligibility_schedule" "owner" {
  group_id             = azuread_group.pam.object_id
  principal_id         = azuread_user.eligible_owner.object_id
  assignment_type      = "owner"
  permanent_assignment = true
  justification        = "required"
}
`, r.ownerTemplate(data))
}
