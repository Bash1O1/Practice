package main

func Dedup(orSlice []int) []int {
	newSlice := make([]int, 0)
	hashmap := make(map[int]bool)
	for _, val := range orSlice {
		if _, ok := hashmap[val]; !ok {
			hashmap[val] = true
			newSlice = append(newSlice, val)
		}
	}
	return newSlice
}
