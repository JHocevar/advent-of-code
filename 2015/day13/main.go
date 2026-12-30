package main

import (
	_ "embed"
	"fmt"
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

func extractInput(input string) map[string]map[string]int {
	m := map[string]map[string]int{}
	for line := range strings.SplitSeq(input, "\n") {
		if len(line) < 1 {
			continue
		}
		segs := strings.Split(line, " ")
		nameA, indicator, valueString, nameB := segs[0], segs[2], segs[3], segs[10]
		value, _ := strconv.Atoi(valueString)
		if indicator == "lose" {
			value = value * -1
		}
		nameB = nameB[:len(nameB)-1]

		if _, ok := m[nameA]; !ok {
			m[nameA] = make(map[string]int)
		}
		m[nameA][nameB] = value
	}
	return m
}

func calculateScore(names []string, weights map[string]map[string]int) int {
	score := 0
	for i, name := range names {
		prevName := i - 1
		if prevName < 0 {
			prevName = len(names) - 1
		}
		nextName := i + 1
		if nextName == len(names) {
			nextName = 0
		}

		score += weights[name][names[prevName]]
		score += weights[name][names[nextName]]
	}
	return score

}

func part1(input string) int {
	m := extractInput(input)
	keys := []string{}
	for name := range m {
		keys = append(keys, name)
	}

	perms := util.Permutations(len(keys), keys)

	bestScore := 0
	for _, perm := range perms {
		score := calculateScore(perm, m)
		if score > bestScore {
			bestScore = score
		}
	}
	return bestScore
}

func part2(input string) int {
	m := extractInput(input)
	keys := []string{}
	for name := range m {
		keys = append(keys, name)
	}

	m["me"] = map[string]int{}
	for _, key := range keys {
		m["me"][key] = 0
		m[key]["me"] = 0
	}

	keys = append(keys, "me")
	perms := util.Permutations(len(keys), keys)

	bestScore := 0
	for _, perm := range perms {
		score := calculateScore(perm, m)
		if score > bestScore {
			bestScore = score
		}
	}
	return bestScore
}
