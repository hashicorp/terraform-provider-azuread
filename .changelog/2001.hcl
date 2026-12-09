change "resource-fix" {
  body = "`azuread_privileged_access_group_assignment_schedule`, `azuread_privileged_access_group_eligibility_schedule` - fix updates to `permanent_assignment` and `duration` being ignored when an expiry is stored in state"
}
