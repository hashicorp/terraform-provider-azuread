// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/go-uuid"
)

type SynchronizationSecretId struct {
	ServicePrincipalId string
}

func SynchronizationSecretID(idString string) (*SynchronizationSecretId, error) {
	parts := strings.Split(idString, "/")
	if len(parts) != 2 {
		return nil, fmt.Errorf("object Resource ID should be in the format {servicePrincipalId}/{type} - but got %q", idString)
	}

	id := SynchronizationSecretId{
		ServicePrincipalId: parts[0],
	}

	if _, err := uuid.ParseUUID(id.ServicePrincipalId); err != nil {
		return nil, fmt.Errorf("servicePrincipalId is not a valid UUID (%q): %+v", id.ServicePrincipalId, err)
	}

	if parts[1] == "" {
		return nil, errors.New("type in {servicePrincipalId}/{type} should not be empty")
	}

	return &id, nil
}
