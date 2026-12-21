// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import "fmt"

type claimsMappingPolicyAssignmentId struct {
	ObjectSubResourceId
	ServicePrincipalId    string
	ClaimsMappingPolicyId string
}

func ClaimsMappingPolicyAssignmentID(idString string) (*claimsMappingPolicyAssignmentId, error) {
	id, err := ObjectSubResourceID(idString, "claimsMappingPolicy")
	if err != nil {
		return nil, fmt.Errorf("unable to parse Claims Mapping Policy Assignment ID: %+v", err)
	}

	return &claimsMappingPolicyAssignmentId{
		ObjectSubResourceId:   *id,
		ServicePrincipalId:    id.objectId,
		ClaimsMappingPolicyId: id.subId,
	}, nil
}
