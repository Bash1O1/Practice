package main

import "fmt"

func RemoveAt(orSlice []int, index int) ([]int, error) {
	length := len(orSlice)
	if length == 0 {
		return nil, fmt.Errorf("RemoveAt: Cannot remove from an empty slice")
	}
	if index >= length || index < 0 {
		return nil, fmt.Errorf("RemoveAt: index %d out of range [0,%d]", index, length-1)
	}
	newSlice := make([]int, length-1)
	for i := range length {
		if i < index {
			newSlice[i] = orSlice[i]
		} else if i > index {
			newSlice[i-1] = orSlice[i]
		}
	}
	return newSlice, nil
}
