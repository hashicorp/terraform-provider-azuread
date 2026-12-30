// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"fmt"
	"os"
	"regexp"
	"testing"
)

func PreCheck(t *testing.T) {
	variables := []string{
		"ARM_CLIENT_ID",
		"ARM_CLIENT_SECRET",
		"ARM_TENANT_ID",
	}

	for _, variable := range variables {
		value := os.Getenv(variable)
		if value == "" {
			t.Fatalf("`%s` must be set for acceptance tests!", variable)
		}
	}
}

func RequiresImportError(resourceName string) *regexp.Regexp {
	message := `[Tt]o be managed via Terraform(?s)(.*)%s`
	return regexp.MustCompile(fmt.Sprintf(message, resourceName))
}
