// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package validation

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// This file is intended to provide a transition from Plugin SDKv1 to Plugin SDKv2
// without introducing a merge conflict into every PR.

// Any returns a SchemaValidateFunc which tests if the provided value
// passes any of the provided SchemaValidateFunc
//
//lint:ignore SA1019 SDKv2 migration - staticcheck's own linter directives are currently being ignored under golanci-lint
func Any(validators ...schema.SchemaValidateFunc) schema.SchemaValidateFunc { //nolint:staticcheck
	return validation.Any(validators...)
}

// IntAtLeast returns a SchemaValidateFunc which tests if the provided value
// is of type int and is at least min (inclusive)
func IntAtLeast(min int) func(any, string) ([]string, []error) {
	return validation.IntAtLeast(min)
}

// IntBetween returns a SchemaValidateFunc which tests if the provided value
// is of type int and is between min and max (inclusive)
func IntBetween(min, max int) func(any, string) ([]string, []error) {
	return validation.IntBetween(min, max)
}

// IsRFC3339Time is a SchemaValidateFunc which tests if the provided value is of type string and a valid RFC33349Time
func IsRFC3339Time(i any, k string) ([]string, []error) {
	return validation.IsRFC3339Time(i, k)
}

// IsUUID is a ValidateFunc that ensures a string can be parsed as UUID
func IsUUID(i any, k string) ([]string, []error) {
	return validation.IsUUID(i, k)
}

// StringInSlice returns a SchemaValidateFunc which tests if the provided value
// is of type string and matches the value of an element in the valid slice
// will test with in lower case if ignoreCase is true
func StringInSlice(valid []string, ignoreCase bool) func(any, string) ([]string, []error) {
	return func(i any, k string) ([]string, []error) {
		return validation.StringInSlice(valid, ignoreCase)(i, k)
	}
}

// StringIsBase64 is a ValidateFunc that ensures a string can be parsed as Base64
func StringIsBase64(i any, k string) ([]string, []error) {
	return validation.StringIsBase64(i, k)
}

// StringIsEmpty is a ValidateFunc that ensures a string has no characters
func StringIsEmpty(i any, k string) ([]string, []error) {
	return validation.StringIsEmpty(i, k)
}

// StringIsNotEmpty is a ValidateFunc that ensures a string is not empty
func StringIsNotEmpty(i any, k string) ([]string, []error) {
	return validation.StringIsNotEmpty(i, k)
}

// StringIsNotWhiteSpace is a ValidateFunc that ensures a string is not empty or consisting entirely of whitespace characters
func StringIsNotWhiteSpace(i any, k string) ([]string, []error) {
	return validation.StringIsNotWhiteSpace(i, k)
}

// StringLenBetween returns a SchemaValidateFunc which tests if the provided value
// is of type string and has length between min and max (inclusive)
func StringLenBetween(min, max int) func(any, string) ([]string, []error) {
	return validation.StringLenBetween(min, max)
}

// StringMatch returns a SchemaValidateFunc which tests if the provided value
// matches a given regexp. Optionally an error message can be provided to
// return something friendlier than "must match some globby regexp".
func StringMatch(r *regexp.Regexp, message string) func(any, string) ([]string, []error) {
	return validation.StringMatch(r, message)
}
