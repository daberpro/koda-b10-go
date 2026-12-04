package sliceproc

import "slices"

func SisipkanAngka(scores []int) []int {
	indexOf66 := slices.Index(scores, 66)
	leftSlice := make([]int, indexOf66+1)
	rightSlice := scores[indexOf66+1:]
	copy(leftSlice, scores)
	leftSlice = append(leftSlice, 88)
	leftSlice = append(leftSlice, rightSlice...)
	return leftSlice
}
