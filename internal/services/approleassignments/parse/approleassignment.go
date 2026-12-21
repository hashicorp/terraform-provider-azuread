// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"fmt"
)

const appRoleAssignment = "appRoleAssignment"

type AppRoleAssignmentId struct {
	ResourceId   string
	AssignmentId string
}

func AppRoleAssignmentID(idString string) (*AppRoleAssignmentId, error) {
	id, err := ObjectSubResourceID(idString, appRoleAssignment)
	if err != nil {
		return nil, fmt.Errorf("unable to parse App Role Assignment ID: %+v", err)
	}

	return &AppRoleAssignmentId{
		ResourceId:   id.objectId,
		AssignmentId: id.subId,
	}, nil
}
