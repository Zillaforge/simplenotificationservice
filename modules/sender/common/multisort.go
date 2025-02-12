// Package multisort extends the official Go Package to expand the functionality provided by Sort Package
package common

import (
	"fmt"
	"reflect"
	"sort"
)

// Less, Len and Swap function are required by the Sort interface
// Less function, checks if value at ith index is less than jth index
func (ms multiSortSlice) Less(i, j int) bool {
	iV := ddd(reflect.ValueOf(ms[i]), globalInputSortKey1)
	jV := ddd(reflect.ValueOf(ms[j]), globalInputSortKey1)
	if iV.Interface() != jV.Interface() || globalInputSortKey2 == "" {
		return getLessValue(iV, jV)
	}
	iV = ddd(reflect.ValueOf(ms[i]), globalInputSortKey2)
	jV = ddd(reflect.ValueOf(ms[j]), globalInputSortKey2)
	return getLessValue(iV, jV)
	// return getLessValue(reflect.ValueOf(ms[i]).FieldByName(getKey()), reflect.ValueOf(ms[j]).FieldByName(getKey()))
}

// Len returns the length of the slice (interface)
func (ms multiSortSlice) Len() int {
	return len(ms)
}

// Swap swaps the element at index i, j
func (ms multiSortSlice) Swap(i, j int) {
	ms[i], ms[j] = ms[j], ms[i]
}

// multiSortInterface, holds the incoming interface
type multiSortInterface interface{}

// multiSortSlice, is used to []interface{} to []multiSortInterface{}
type multiSortSlice []multiSortInterface

var globalInputSortKey1, globalInputSortKey2 string

// MultiSorted takes in a unsortedSlice interface and the inputSortKeys []string, ascendingSortOrder []bool
// returns the sorted slice based on the keys specified by sortKeys and ascendingSortOrder values
// returns []multiSortInterface, and error
// []multiSortInterface can be taken as interface in Clients program and can be converted to desired type
func MultiSorted(unsortedSlice interface{}, inputSortKey1, inputSortKey2 string, ascendingSortOrder bool) ([]multiSortInterface, error) {
	globalInputSortKey1, globalInputSortKey2 = inputSortKey1, inputSortKey2

	// return if not a slice
	if reflect.TypeOf(unsortedSlice).Kind() != reflect.Slice {
		return nil, fmt.Errorf("input is not a slice")
	}

	// Copy the input to the multiSortSlice T
	ms := copyUnsortedSliceToMultiSorted(unsortedSlice)
	if len(ms) == 0 {
		return ms, nil
	}
	// reflectValue := reflect.ValueOf(ms[0]).FieldByName(getKey())
	reflectValue := ddd(reflect.ValueOf(ms[0]), inputSortKey1)
	if !reflectValue.IsValid() {
		return ms, fmt.Errorf("%v, not present (as key) on the input slice", inputSortKey1)
	}

	// sort on the basis of default ordering if no user defined sort order is present
	if ascendingSortOrder {
		sort.Sort(ms)
	} else {
		sort.Sort(sort.Reverse(ms))
	}
	return ms, nil
}

func ddd(v reflect.Value, key string) reflect.Value {
	for _, vKey := range v.MapKeys() {
		if vKey.String() == key {
			return v.MapIndex(vKey)
		}
	}
	return reflect.Value{}
}

// copyUnsortedSliceToMultiSorted, converts T.interface{} -> T.multiSortSlice (T.[]multiSortInterface)
func copyUnsortedSliceToMultiSorted(unsortedSlice interface{}) multiSortSlice {
	var sortSlice multiSortSlice
	reflectCopy := reflect.Indirect(reflect.ValueOf(unsortedSlice))
	for i := 0; i < reflectCopy.Len(); i++ {
		// fmt.Println("====> ", reflectCopy.Index(i).Interface())
		sortSlice = append(sortSlice, reflectCopy.Index(i).Interface())
	}
	return sortSlice
}

// getLessValue, based on the type of values, for which we are sorting. This function converts it into equivalent types
// It performs the calculation required by Less function in sort interface and returns a Bool
func getLessValue(msI, msJ reflect.Value) bool {
	switch msI.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return msI.Int() < msJ.Int()
	case reflect.Float32, reflect.Float64:
		return msI.Float() < msJ.Float()
	default:
		return fmt.Sprintf("%s", msI.Interface()) < fmt.Sprintf("%s", msJ.Interface())
	}
}

// Help, provides a use case of how to convert the T.([]interface) into the required type
// desiredType is the type which the client sends in the data
// The motive being, that developer does not have to go back to github to figure out what to do with the sorted slice
func Help() string {
	return `outputSlice, err := MultiSorted(inputSlice, inputKeys, inputOrder)
	for i := range outputSlice {
		outputSlice[i] = outputSlice[i].(desiredType)
	}`
}
