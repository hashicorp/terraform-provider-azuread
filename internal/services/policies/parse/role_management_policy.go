// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/tf/validation"
)

type RoleManagementPolicyId struct {
	PolicyId  string
	ScopeId   string
	ScopeType string
}

func NewRoleManagementPolicyID(scopeType, scopeId, policyId string) *RoleManagementPolicyId {
	return &RoleManagementPolicyId{
		ScopeType: scopeType,
		ScopeId:   scopeId,
		PolicyId:  policyId,
	}
}

func ParseRoleManagementPolicyID(input string) (*RoleManagementPolicyId, error) {
	parts := strings.Split(input, "_")
	if len(parts) != 3 {
		return nil, errors.New("parsing RoleManagementPolicyId: invalid format")
	}

	id := RoleManagementPolicyId{
		ScopeType: parts[0],
		ScopeId:   parts[1],
		PolicyId:  parts[2],
	}

	if _, err := validation.IsUUID(id.ScopeId, "ScopeId"); len(err) > 0 {
		return nil, fmt.Errorf("parsing RoleManagementPolicyId ScopeId: %+v", err)
	}

	if _, err := validation.IsUUID(id.PolicyId, "PolicyId"); len(err) > 0 {
		return nil, fmt.Errorf("parsing RoleManagementPolicyId PolicyId: %+v", err)
	}

	if id.ScopeType != scopeTypeDirectory &&
		id.ScopeType != scopeTypeDirectoryRole &&
		id.ScopeType != scopeTypeGroup {
		return nil, errors.New("parsing RoleManagementPolicyId: invalid ScopeType")
	}

	return &id, nil
}

func ValidateRoleManagementPolicyID(input any, key string) (warnings []string, errors []error) {
	v, ok := input.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected %q to be a string", key))
		return
	}

	if _, err := ParseRoleManagementPolicyID(v); err != nil {
		errors = append(errors, err)
	}

	return
}

func (id *RoleManagementPolicyId) ID() string {
	return strings.Join([]string{id.ScopeType, id.ScopeId, id.PolicyId}, "_")
}

func (id *RoleManagementPolicyId) String() string {
	return "Role Management Policy Assignment ID: " + id.ID()
}
