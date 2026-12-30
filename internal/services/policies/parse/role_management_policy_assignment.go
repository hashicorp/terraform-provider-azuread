// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-provider-azuread/internal/helpers/tf/validation"
)

type RoleManagementPolicyAssignmentId struct {
	PolicyId         string
	RoleDefinitionId string
	ScopeId          string
	ScopeType        string
}

func ParseRoleManagementPolicyAssignmentID(input string) (*RoleManagementPolicyAssignmentId, error) {
	parts := strings.Split(input, "_")
	if len(parts) != 4 {
		return nil, errors.New("parsing RoleManagementPolicyAssignmentId: invalid format")
	}

	id := RoleManagementPolicyAssignmentId{
		ScopeType:        parts[0],
		ScopeId:          parts[1],
		PolicyId:         parts[2],
		RoleDefinitionId: parts[3],
	}

	if _, err := validation.IsUUID(id.ScopeId, "ScopeId"); len(err) > 0 {
		return nil, fmt.Errorf("parsing RoleManagementPolicyAssignmentId: %+v", err)
	}

	if _, err := validation.IsUUID(id.PolicyId, "PolicyId"); len(err) > 0 {
		return nil, fmt.Errorf("parsing RoleManagementPolicyAssignmentId: %+v", err)
	}

	switch id.ScopeType {
	case scopeTypeDirectory, scopeTypeDirectoryRole:
		if _, err := validation.IsUUID(id.RoleDefinitionId, "RoleDefinitionId"); len(err) > 0 {
			return nil, fmt.Errorf("parsing RoleManagementPolicyAssignmentId: %+v", err)
		}
	case scopeTypeGroup:
		if id.RoleDefinitionId != roleDefinitionIdMember &&
			id.RoleDefinitionId != roleDefinitionIdOwner {
			return nil, errors.New("parsing RoleManagementPolicyAssignmentId: invalid RoleDefinitionId")
		}
	default:
		return nil, errors.New("parsing RoleManagementPolicyAssignmentId: invalid ScopeType")
	}

	return &id, nil
}
