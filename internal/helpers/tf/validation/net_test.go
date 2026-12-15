// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package validation

import (
	"testing"
)

func TestPrefixLengthAtLeast(t *testing.T) {
	cases := []struct {
		MinLength int
		Value     string
		TestName  string
		ErrCount  int
	}{
		{
			MinLength: 8,
			Value:     "10.0.0.0/8",
			TestName:  "Valid_Exact",
			ErrCount:  0,
		},
		{
			MinLength: 16,
			Value:     "192.168.0.0/24",
			TestName:  "Valid_Larger",
			ErrCount:  0,
		},
		{
			MinLength: 8,
			Value:     "10.0.0.0/4",
			TestName:  "Invalid_Smaller",
			ErrCount:  1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.TestName, func(t *testing.T) {
			warnings, errors := PrefixLengthAtLeast(tc.MinLength)(tc.Value, "test")

			if len(warnings) > 0 {
				t.Fatalf("Expected PrefixLengthAtLeast to have %d not %d warnings for %q", 0, len(warnings), tc.TestName)
			}
			if len(errors) != tc.ErrCount {
				t.Fatalf("Expected PrefixLengthAtLeast to have %d not %d errors for %q", tc.ErrCount, len(errors), tc.TestName)
			}
		})
	}
}
