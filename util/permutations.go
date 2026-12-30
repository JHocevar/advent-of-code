package util

import (
	"slices"
)

// Basic Heap's Algorithm: https://en.wikipedia.org/wiki/Heap%27s_algorithm
func Permutations(k int, keys []string) [][]string {
	perms := [][]string{slices.Clone(keys)}
	if k == 1 {
		return perms
	}

	for _, p := range Permutations(k-1, keys) {
		perms = append(perms, p)
	}

	for i := 0; i < k-1; i++ {
		if k%2 == 0 {
			keys[i], keys[k-1] = keys[k-1], keys[i]
		} else {
			keys[0], keys[k-1] = keys[k-1], keys[0]
		}
		for _, p := range Permutations(k-1, keys) {
			perms = append(perms, p)
		}
	}

	return perms
}
