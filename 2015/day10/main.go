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

func translate(input string) string {
	var output strings.Builder
	count := 1
	for i := 0; i < len(input); i++ {
		count = 1
		if i > 0 && input[i-1] == input[i] {
			continue
		}
		for j := i + 1; j < len(input); j++ {
			if input[i] == input[j] {
				count += 1
			} else {
				break
			}
		}
		countStr := strconv.Itoa(count)
		output.WriteString(countStr)
		output.WriteString(string(input[i]))
	}
	return output.String()
}

func part1(input string) int {
	for range 40 {
		input = translate(input)
		// fmt.Println(input)
	}
	return len(input)
}

func part2(input string) int {
	for range 50 {
		input = translate(input)
		// fmt.Println(input)
	}
	return len(input)
}
