// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import "fmt"

type AdministrativeUnitMemberId struct {
	ObjectSubResourceId
	AdministrativeUnitId string
	MemberId             string
}

func AdministrativeUnitMemberID(idString string) (*AdministrativeUnitMemberId, error) {
	id, err := ObjectSubResourceID(idString, "member")
	if err != nil {
		return nil, fmt.Errorf("unable to parse Member ID: %+v", err)
	}

	return &AdministrativeUnitMemberId{
		ObjectSubResourceId:  *id,
		AdministrativeUnitId: id.objectId,
		MemberId:             id.subId,
	}, nil
}
