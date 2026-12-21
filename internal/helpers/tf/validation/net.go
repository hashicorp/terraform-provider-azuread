// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package validation

import (
	"fmt"
	"net/netip"
)

func PrefixLengthAtLeast(minLength int) func(any, string) ([]string, []error) {
	return func(i any, k string) (warnings []string, errors []error) {
		if warnings, errors = StringIsNotEmpty(i, k); len(errors) > 0 {
			return warnings, errors
		}

		prefix, err := netip.ParsePrefix(i.(string))
		if err != nil {
			return nil, []error{fmt.Errorf("expected %q to be a valid IPv4 or IPv6 prefix", k)}
		}

		if prefixLength := prefix.Bits(); prefixLength < minLength {
			return nil, []error{fmt.Errorf("expected %q to have a prefix length at least %d, got %d", k, minLength, prefixLength)}
		}

		return
	}
}
