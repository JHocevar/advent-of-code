package main

import (
	_ "embed"
	"fmt"
	"slices"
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
	naughtyStringSegments := []string{"ab", "cd", "pq", "xy"}
	vowels := []rune{'a', 'e', 'i', 'o', 'u'}

	niceStrings := []string{}
	doubleLetter := false
	naughty := false
	vowelCount := 0
	for val := range strings.SplitSeq(input, "\n") {
		vowelCount = 0
		doubleLetter = false
		naughty = false
		for i, c := range val {
			if slices.Contains(vowels, c) {
				vowelCount += 1
			}
			if !doubleLetter && i < len(val)-1 && rune(val[i+1]) == c {
				doubleLetter = true
			}
			if i < len(val)-1 && slices.Contains(naughtyStringSegments, val[i:i+2]) {
				naughty = true
				break
			}
		}
		if !naughty && vowelCount >= 3 && doubleLetter {
			niceStrings = append(niceStrings, val)
		}
	}
	return len(niceStrings)
}

func part2(input string) int {
	hasPairs := false
	hasRepeatLetter := false

	niceWords := []string{}
	for val := range strings.SplitSeq(input, "\n") {
		hasPairs = false
		hasRepeatLetter = false
		for i, c := range val {
			if i > len(val)-3 {
				break
			}
			pair := val[i : i+2]
			if strings.Contains(val[:i], pair) || strings.Contains(val[i+2:], pair) {
				hasPairs = true
			}
			if rune(val[i+2]) == c {
				hasRepeatLetter = true
			}
		}
		if hasPairs && hasRepeatLetter {
			niceWords = append(niceWords, val)
		}
	}
	return len(niceWords)
}
