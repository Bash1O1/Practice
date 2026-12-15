package main

import "fmt"

func InsertAt(orSlice []int, index int, value int) ([]int, error) {
	length := len(orSlice)
	if index > length || index < 0 {
		return nil, fmt.Errorf("InsertAt: index %d out of range[0, %d]", index, length+1)
	}
	newSlice := make([]int, length+1)
	for i := range newSlice {
		if i < index {
			newSlice[i] = orSlice[i]
		} else if i == index {
			newSlice[i] = value
		} else {
			newSlice[i] = orSlice[i-1]
		}
	}
	return newSlice, nil
}
