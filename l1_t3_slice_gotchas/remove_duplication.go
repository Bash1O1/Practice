package main

func Dedup(orSlice []int) []int {
	newSlice := make([]int, 0)
	hashmap := make(map[int]int, 0)
	for _, val := range orSlice {
		if _, ok := hashmap[val]; !ok {
			hashmap[val] = 1
			newSlice = append(newSlice, val)
		}
	}
	return newSlice
}
