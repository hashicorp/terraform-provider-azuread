// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package tf

func ExpandStringSlice(input []any) []string {
	result := make([]string, 0)
	for _, item := range input {
		result = append(result, item.(string))
	}
	return result
}

func ExpandStringSlicePtr(input []any) *[]string {
	result := ExpandStringSlice(input)
	return &result
}

func FlattenStringSlice(input []string) []any {
	result := make([]any, 0)
	for _, item := range input {
		result = append(result, item)
	}
	return result
}

func FlattenStringSlicePtr(input *[]string) []any {
	result := make([]any, 0)
	if input != nil {
		result = FlattenStringSlice(*input)
	}
	return result
}
