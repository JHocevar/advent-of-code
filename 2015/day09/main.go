package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jhocevar/advent-of-code/util"
)

//go:embed input.txt
var input string

func main() {
	ans := util.RunPart(part1, part2, input)
	fmt.Println(ans)
}

func part1(input string) int {
	paths := make(map[string]map[string]int)
	allKeys := make(map[string]struct{})

	for line := range strings.SplitSeq(input, "\n") {
		if len(line) < 1 {
			continue
		}
		segs := strings.Split(line, " ")
		locA, locB := segs[0], segs[2]
		dist, _ := strconv.Atoi(segs[4])

		if _, ok := paths[locA]; !ok {
			paths[locA] = make(map[string]int)
		}
		if _, ok := paths[locB]; !ok {
			paths[locB] = make(map[string]int)
		}
		allKeys[locA] = struct{}{}
		allKeys[locB] = struct{}{}

		paths[locA][locB] = dist
		paths[locB][locA] = dist
	}

	keys := []string{}
	for key := range allKeys {
		keys = append(keys, key)
	}
	perms := util.Permutations(len(keys), keys)
	smallestDistance := math.MaxInt
	for _, perm := range perms {
		distance := 0
		for i := range perm {
			if i == len(perm)-1 {
				continue
			}
			distance += paths[perm[i]][perm[i+1]]
		}
		if distance < smallestDistance {
			smallestDistance = distance
		}
	}
	return smallestDistance
}

func part2(input string) int {
	paths := make(map[string]map[string]int)
	allKeys := make(map[string]struct{})

	for line := range strings.SplitSeq(input, "\n") {
		if len(line) < 1 {
			continue
		}
		segs := strings.Split(line, " ")
		locA, locB := segs[0], segs[2]
		dist, _ := strconv.Atoi(segs[4])

		if _, ok := paths[locA]; !ok {
			paths[locA] = make(map[string]int)
		}
		if _, ok := paths[locB]; !ok {
			paths[locB] = make(map[string]int)
		}
		allKeys[locA] = struct{}{}
		allKeys[locB] = struct{}{}

		paths[locA][locB] = dist
		paths[locB][locA] = dist
	}

	keys := []string{}
	for key := range allKeys {
		keys = append(keys, key)
	}
	perms := util.Permutations(len(keys), keys)
	longestDistance := 0
	for _, perm := range perms {
		distance := 0
		for i := range perm {
			if i == len(perm)-1 {
				continue
			}
			distance += paths[perm[i]][perm[i+1]]
		}
		if distance > longestDistance {
			longestDistance = distance
		}
	}
	return longestDistance
}
