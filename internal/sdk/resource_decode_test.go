// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"reflect"
	"testing"
)

type decodeTestData struct {
	State       map[string]any
	Input       any
	Expected    any
	ExpectError bool
}

func TestDecode_TopLevelFieldsRequired(t *testing.T) {
	type SimpleType struct {
		String        string            `tfschema:"string"`
		Number        int               `tfschema:"number"`
		Price         float64           `tfschema:"price"`
		Enabled       bool              `tfschema:"enabled"`
		ListOfFloats  []float64         `tfschema:"list_of_floats"`
		ListOfNumbers []int             `tfschema:"list_of_numbers"`
		ListOfStrings []string          `tfschema:"list_of_strings"`
		MapOfBools    map[string]bool   `tfschema:"map_of_bools"`
		MapOfNumbers  map[string]int    `tfschema:"map_of_numbers"`
		MapOfStrings  map[string]string `tfschema:"map_of_strings"`
	}
	decodeTestData{
		State: map[string]any{
			"number":  int64(42),
			"price":   float64(129.99),
			"string":  "world",
			"enabled": true,
			"list_of_floats": []any{
				1.0,
				2.0,
				3.0,
				1.234567890,
			},
			"list_of_numbers": []any{1, 2, 3},
			"list_of_strings": []any{
				"have",
				"you",
				"heard",
			},
			"map_of_bools": map[string]any{
				"awesome_feature": true,
			},
			"map_of_numbers": map[string]any{
				"hello": 1,
				"there": 3,
			},
			"map_of_strings": map[string]any{
				"hello":   "there",
				"salut":   "tous les monde",
				"guten":   "tag",
				"morning": "alvaro",
			},
		},
		Input: &SimpleType{},
		Expected: &SimpleType{
			String:  "world",
			Price:   129.99,
			Enabled: true,
			Number:  42,
			ListOfFloats: []float64{
				1.0,
				2.0,
				3.0,
				1.234567890,
			},
			ListOfNumbers: []int{1, 2, 3},
			ListOfStrings: []string{
				"have",
				"you",
				"heard",
			},
			MapOfBools: map[string]bool{
				"awesome_feature": true,
			},
			MapOfNumbers: map[string]int{
				"hello": 1,
				"there": 3,
			},
			MapOfStrings: map[string]string{
				"hello":   "there",
				"salut":   "tous les monde",
				"guten":   "tag",
				"morning": "alvaro",
			},
		},
		ExpectError: false,
	}.test(t)
}

func TestDecode_TopLevelFieldsComputedNoValues(t *testing.T) {
	// NOTE: this scenario covers Create without any existing Computed values
	type SimpleType struct {
		ComputedMapOfBools   map[string]bool    `tfschema:"computed_map_of_bools"`
		ComputedMapOfFloats  map[string]float64 `tfschema:"computed_map_of_floats"`
		ComputedMapOfInts    map[string]int     `tfschema:"computed_map_of_ints"`
		ComputedMapOfStrings map[string]string  `tfschema:"computed_map_of_strings"`
	}
	decodeTestData{
		State: map[string]any{
			"computed_map_of_bools":   map[string]any{},
			"computed_map_of_floats":  map[string]any{},
			"computed_map_of_ints":    map[string]any{},
			"computed_map_of_strings": map[string]any{},
		},
		Input: &SimpleType{},
		Expected: &SimpleType{
			ComputedMapOfBools:   map[string]bool{},
			ComputedMapOfFloats:  map[string]float64{},
			ComputedMapOfInts:    map[string]int{},
			ComputedMapOfStrings: map[string]string{},
		},
		ExpectError: false,
	}.test(t)
}

func TestDecode_TopLevelFieldsComputedWithValues(t *testing.T) {
	// NOTE: this scenario covers Update/Read with existing Computed values or Computed/Optional
	type SimpleType struct {
		ComputedMapOfBools   map[string]bool    `tfschema:"computed_map_of_bools"`
		ComputedMapOfFloats  map[string]float64 `tfschema:"computed_map_of_floats"`
		ComputedMapOfInts    map[string]int     `tfschema:"computed_map_of_ints"`
		ComputedMapOfStrings map[string]string  `tfschema:"computed_map_of_strings"`
	}
	decodeTestData{
		State: map[string]any{
			"computed_map_of_bools": map[string]any{
				"bingo": true,
				"bango": false,
			},
			"computed_map_of_floats": map[string]any{
				"bingo": -2.197234,
				"bango": 3.123456789,
			},
			"computed_map_of_ints": map[string]any{
				"bingo": 2197234,
				"bango": 3123456789,
			},
			"computed_map_of_strings": map[string]any{
				"matthew": "brisket",
				"tom":     "coffee",
			},
		},
		Input: &SimpleType{},
		Expected: &SimpleType{
			ComputedMapOfBools: map[string]bool{
				"bingo": true,
				"bango": false,
			},
			ComputedMapOfFloats: map[string]float64{
				"bingo": -2.197234,
				"bango": 3.123456789,
			},
			ComputedMapOfInts: map[string]int{
				"bingo": 2197234,
				"bango": 3123456789,
			},
			ComputedMapOfStrings: map[string]string{
				"matthew": "brisket",
				"tom":     "coffee",
			},
		},
		ExpectError: false,
	}.test(t)
}

func TestDecode_TopLevelFieldsOptional(t *testing.T) {
	type SimpleType struct {
		String        string            `tfschema:"string"`
		Number        int               `tfschema:"number"`
		Price         float64           `tfschema:"price"`
		Enabled       bool              `tfschema:"enabled"`
		ListOfFloats  []float64         `tfschema:"list_of_floats"`
		ListOfNumbers []int             `tfschema:"list_of_numbers"`
		ListOfStrings []string          `tfschema:"list_of_strings"`
		MapOfBools    map[string]bool   `tfschema:"map_of_bools"`
		MapOfNumbers  map[string]int    `tfschema:"map_of_numbers"`
		MapOfStrings  map[string]string `tfschema:"map_of_strings"`
	}
	decodeTestData{
		State: map[string]any{
			"number":          int64(0),
			"price":           float64(0),
			"string":          "",
			"enabled":         false,
			"list_of_floats":  []float64{},
			"list_of_numbers": []int{},
			"list_of_strings": []string{},
			"map_of_bools":    map[string]any{},
			"map_of_numbers":  map[string]any{},
			"map_of_strings":  map[string]any{},
		},
		Input: &SimpleType{},
		Expected: &SimpleType{
			MapOfBools:   map[string]bool{},
			MapOfNumbers: map[string]int{},
			MapOfStrings: map[string]string{},
		},
		ExpectError: false,
	}.test(t)
}

func TestDecode_TopLevelFieldsComputed(t *testing.T) {
	type SimpleType struct {
		ComputedString        string   `tfschema:"computed_string"`
		ComputedNumber        int      `tfschema:"computed_number"`
		ComputedBool          bool     `tfschema:"computed_bool"`
		ComputedListOfNumbers []int    `tfschema:"computed_list_of_numbers"`
		ComputedListOfStrings []string `tfschema:"computed_list_of_strings"`
	}
	decodeTestData{
		State: map[string]any{
			"computed_string":          "je suis computed",
			"computed_number":          int64(732),
			"computed_bool":            true,
			"computed_list_of_numbers": []any{1, 2, 3},
			"computed_list_of_strings": []any{
				"have",
				"you",
				"heard",
			},
		},
		Input: &SimpleType{},
		Expected: &SimpleType{
			ComputedString:        "je suis computed",
			ComputedNumber:        732,
			ComputedBool:          true,
			ComputedListOfNumbers: []int{1, 2, 3},
			ComputedListOfStrings: []string{
				"have",
				"you",
				"heard",
			},
		},
		ExpectError: false,
	}.test(t)
}

func TestResourceDecode_NestedOneLevelDeepEmpty(t *testing.T) {
	type Inner struct {
		Value string `tfschema:"value"`
	}
	type Type struct {
		NestedObject []Inner `tfschema:"inner"`
	}
	decodeTestData{
		State: map[string]any{
			"inner": []any{},
		},
		Input: &Type{},
		Expected: &Type{
			NestedObject: []Inner{},
		},
	}.test(t)
}

func TestResourceDecode_NestedOneLevelDeepSingle(t *testing.T) {
	type Inner struct {
		String        string            `tfschema:"string"`
		Number        int               `tfschema:"number"`
		Price         float64           `tfschema:"price"`
		Enabled       bool              `tfschema:"enabled"`
		ListOfFloats  []float64         `tfschema:"list_of_floats"`
		ListOfNumbers []int             `tfschema:"list_of_numbers"`
		ListOfStrings []string          `tfschema:"list_of_strings"`
		MapOfBools    map[string]bool   `tfschema:"map_of_bools"`
		MapOfNumbers  map[string]int    `tfschema:"map_of_numbers"`
		MapOfStrings  map[string]string `tfschema:"map_of_strings"`
	}
	type Type struct {
		NestedObject []Inner `tfschema:"inner"`
	}
	decodeTestData{
		State: map[string]any{
			"inner": []any{
				map[string]any{
					"number":  int64(42),
					"price":   float64(129.99),
					"string":  "world",
					"enabled": true,
					"list_of_floats": []any{
						1.0,
						2.0,
						3.0,
						1.234567890,
					},
					"list_of_numbers": []any{1, 2, 3},
					"list_of_strings": []any{
						"have",
						"you",
						"heard",
					},
					"map_of_bools": map[string]any{
						"awesome_feature": true,
					},
					"map_of_numbers": map[string]any{
						"hello": 1,
						"there": 3,
					},
					"map_of_strings": map[string]any{
						"hello":   "there",
						"salut":   "tous les monde",
						"guten":   "tag",
						"morning": "alvaro",
					},
				},
			},
		},
		Input: &Type{},
		Expected: &Type{
			NestedObject: []Inner{
				{
					String:  "world",
					Number:  42,
					Price:   129.99,
					Enabled: true,
					ListOfFloats: []float64{
						1.0,
						2.0,
						3.0,
						1.234567890,
					},
					ListOfNumbers: []int{1, 2, 3},
					ListOfStrings: []string{
						"have",
						"you",
						"heard",
					},
					MapOfBools: map[string]bool{
						"awesome_feature": true,
					},
					MapOfNumbers: map[string]int{
						"hello": 1,
						"there": 3,
					},
					MapOfStrings: map[string]string{
						"hello":   "there",
						"salut":   "tous les monde",
						"guten":   "tag",
						"morning": "alvaro",
					},
				},
			},
		},
	}.test(t)
}

func TestResourceDecode_NestedOneLevelDeepSingleOmittedValues(t *testing.T) {
	type Inner struct {
		String        string            `tfschema:"string"`
		Number        int               `tfschema:"number"`
		Price         float64           `tfschema:"price"`
		Enabled       bool              `tfschema:"enabled"`
		ListOfFloats  []float64         `tfschema:"list_of_floats"`
		ListOfNumbers []int             `tfschema:"list_of_numbers"`
		ListOfStrings []string          `tfschema:"list_of_strings"`
		MapOfBools    map[string]bool   `tfschema:"map_of_bools"`
		MapOfNumbers  map[string]int    `tfschema:"map_of_numbers"`
		MapOfStrings  map[string]string `tfschema:"map_of_strings"`
	}
	type Type struct {
		NestedObject []Inner `tfschema:"inner"`
	}
	decodeTestData{
		State: map[string]any{
			"inner": []any{
				map[string]any{
					"number":          int64(0),
					"price":           float64(0),
					"string":          "",
					"enabled":         false,
					"list_of_floats":  []float64{},
					"list_of_numbers": []int{},
					"list_of_strings": []string{},
					"map_of_bools":    map[string]any{},
					"map_of_numbers":  map[string]any{},
					"map_of_strings":  map[string]any{},
				},
			},
		},
		Input: &Type{},
		Expected: &Type{
			NestedObject: []Inner{
				{
					MapOfBools:   map[string]bool{},
					MapOfNumbers: map[string]int{},
					MapOfStrings: map[string]string{},
				},
			},
		},
	}.test(t)
}

func TestResourceDecode_NestedOneLevelDeepSingleMultiple(t *testing.T) {
	type Inner struct {
		Value string `tfschema:"value"`
	}
	type Type struct {
		NestedObject []Inner `tfschema:"inner"`
	}
	decodeTestData{
		State: map[string]any{
			"inner": []any{
				map[string]any{
					"value": "first",
				},
				map[string]any{
					"value": "second",
				},
				map[string]any{
					"value": "third",
				},
			},
		},
		Input: &Type{},
		Expected: &Type{
			NestedObject: []Inner{
				{
					Value: "first",
				},
				{
					Value: "second",
				},
				{
					Value: "third",
				},
			},
		},
	}.test(t)
}

func TestResourceDecode_NestedThreeLevelsDeepEmpty(t *testing.T) {
	type ThirdInner struct {
		Value string `tfschema:"value"`
	}
	type SecondInner struct {
		Third []ThirdInner `tfschema:"third"`
	}
	type FirstInner struct {
		Second []SecondInner `tfschema:"second"`
	}
	type Type struct {
		First []FirstInner `tfschema:"first"`
	}

	t.Log("Top Level Empty")
	decodeTestData{
		State: map[string]any{
			"first": []any{},
		},
		Input: &Type{},
		Expected: &Type{
			First: []FirstInner{},
		},
	}.test(t)

	t.Log("Second Level Empty")
	decodeTestData{
		State: map[string]any{
			"first": []any{
				map[string]any{
					"second": []any{},
				},
			},
		},
		Input: &Type{},
		Expected: &Type{
			First: []FirstInner{
				{
					Second: []SecondInner{},
				},
			},
		},
	}.test(t)

	t.Log("Third Level Empty")
	decodeTestData{
		State: map[string]any{
			"first": []any{
				map[string]any{
					"second": []any{
						map[string]any{
							"third": []any{},
						},
					},
				},
			},
		},
		Input: &Type{},
		Expected: &Type{
			First: []FirstInner{
				{
					Second: []SecondInner{
						{
							Third: []ThirdInner{},
						},
					},
				},
			},
		},
	}.test(t)
}

func TestResourceDecode_NestedThreeLevelsDeepSingleItem(t *testing.T) {
	type ThirdInner struct {
		Value string `tfschema:"value"`
	}
	type SecondInner struct {
		Third []ThirdInner `tfschema:"third"`
	}
	type FirstInner struct {
		Second []SecondInner `tfschema:"second"`
	}
	type Type struct {
		First []FirstInner `tfschema:"first"`
	}

	decodeTestData{
		State: map[string]any{
			"first": []any{
				map[string]any{
					"second": []any{
						map[string]any{
							"third": []any{
								map[string]any{
									"value": "salut",
								},
							},
						},
					},
				},
			},
		},
		Input: &Type{},
		Expected: &Type{
			First: []FirstInner{
				{
					Second: []SecondInner{
						{
							Third: []ThirdInner{
								{
									Value: "salut",
								},
							},
						},
					},
				},
			},
		},
	}.test(t)
}

func TestResourceDecode_NestedThreeLevelsDeepMultipleItems(t *testing.T) {
	type ThirdInner struct {
		Value string `tfschema:"value"`
	}
	type SecondInner struct {
		Value string       `tfschema:"value"`
		Third []ThirdInner `tfschema:"third"`
	}
	type FirstInner struct {
		Value  string        `tfschema:"value"`
		Second []SecondInner `tfschema:"second"`
	}
	type Type struct {
		First []FirstInner `tfschema:"first"`
	}

	decodeTestData{
		State: map[string]any{
			"first": []any{
				map[string]any{
					"value": "first - 1",
					"second": []any{
						map[string]any{
							"value": "second - 1",
							"third": []any{
								map[string]any{
									"value": "third - 1",
								},
								map[string]any{
									"value": "third - 2",
								},
								map[string]any{
									"value": "third - 3",
								},
							},
						},
						map[string]any{
							"value": "second - 2",
							"third": []any{
								map[string]any{
									"value": "third - 4",
								},
								map[string]any{
									"value": "third - 5",
								},
								map[string]any{
									"value": "third - 6",
								},
							},
						},
					},
				},
				map[string]any{
					"value": "first - 2",
					"second": []any{
						map[string]any{
							"value": "second - 3",
							"third": []any{
								map[string]any{
									"value": "third - 7",
								},
								map[string]any{
									"value": "third - 8",
								},
							},
						},
						map[string]any{
							"value": "second - 4",
							"third": []any{
								map[string]any{
									"value": "third - 9",
								},
							},
						},
					},
				},
			},
		},
		Input: &Type{},
		Expected: &Type{
			First: []FirstInner{
				{
					Value: "first - 1",
					Second: []SecondInner{
						{
							Value: "second - 1",
							Third: []ThirdInner{
								{
									Value: "third - 1",
								},
								{
									Value: "third - 2",
								},
								{
									Value: "third - 3",
								},
							},
						},
						{
							Value: "second - 2",
							Third: []ThirdInner{
								{
									Value: "third - 4",
								},
								{
									Value: "third - 5",
								},
								{
									Value: "third - 6",
								},
							},
						},
					},
				},
				{
					Value: "first - 2",
					Second: []SecondInner{
						{
							Value: "second - 3",
							Third: []ThirdInner{
								{
									Value: "third - 7",
								},
								{
									Value: "third - 8",
								},
							},
						},
						{
							Value: "second - 4",
							Third: []ThirdInner{
								{
									Value: "third - 9",
								},
							},
						},
					},
				},
			},
		},
	}.test(t)
}

func (testData decodeTestData) test(t *testing.T) {
	debugLogger := ConsoleLogger{}
	state := testData.stateWrapper()
	if err := decodeReflectedType(testData.Input, state, debugLogger); err != nil {
		if testData.ExpectError {
			// we're good
			return
		}

		t.Fatalf("unexpected error: %+v", err)
	}
	if testData.ExpectError {
		t.Fatalf("expected an error but didn't get one!")
	}

	if !reflect.DeepEqual(testData.Input, testData.Expected) {
		t.Fatalf("\nExpected: %+v\n\n Received %+v\n\n", testData.Expected, testData.Input)
	}
}

func (testData decodeTestData) stateWrapper() testDataGetter {
	return testDataGetter{
		values: testData.State,
	}
}

type testDataGetter struct {
	values map[string]any
}

func (td testDataGetter) Get(key string) any {
	return td.values[key]
}

func (td testDataGetter) GetOk(key string) (any, bool) {
	val, ok := td.values[key]
	return val, ok
}

func (td testDataGetter) GetOkExists(key string) (any, bool) {
	// for the purposes of this test this should be sufficient, maybe?
	val, ok := td.values[key]
	return val, ok
}
