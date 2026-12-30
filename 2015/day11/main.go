package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/jhocevar/advent-of-code/util"
)

//go:embed input.txt
var input string

func main() {
	ans := util.RunPartStr(part1, part2, input)
	fmt.Println(ans)
}

func incrementPassword(input string) string {
	lastIndex := len(input) - 1
	lastChar := input[lastIndex]
	lastChar += 1
	if lastChar > 'z' {
		return incrementPassword(input[:lastIndex]) + "a"
	}
	return input[:lastIndex] + string(lastChar)
}

func isValidPassword(password string) bool {
	// Rule 1 - includes straight
	valid := false
	for i := range len(password) - 2 {
		if password[i]+1 == password[i+1] && password[i]+2 == password[i+2] {
			valid = true
		}
	}
	if !valid {
		return false
	}

	// Rule 2 - contains no i, o, l
	invalidLetters := []string{"i", "o", "l"}
	for _, letter := range invalidLetters {
		if strings.Contains(password, letter) {
			return false
		}
	}

	// Rule 3 - 2 matching pairs
	valid = false
	for i := range len(password) - 1 {
		if password[i] == password[i+1] {
			for j := i + 2; j < len(password)-1; j++ {
				if password[j] == password[j+1] {
					valid = true
				}
			}
		}
	}

	if !valid {
		return false
	}

	return true
}

func part1(input string) string {
	for {
		input = incrementPassword(input)
		if isValidPassword(input) {
			return input
		}
	}
}

func part2(input string) string {
	input = part1(input)
	return part1(input)
}
