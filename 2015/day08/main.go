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
	ans := util.RunPart(part1, part2, input)
	fmt.Println(ans)
}

func part1(input string) int {
	stringCodeCount := 0
	memoryCount := 0
	for line := range strings.SplitSeq(input, "\n") {
		if len(line) < 1 {
			continue
		}
		stringCodeCount += len(line)

		// Strip off start and end quote
		line = line[1 : len(line)-1]
		line = strings.ReplaceAll(line, "\\\\", "X")
		line = strings.ReplaceAll(line, "\\\"", "X")
		for {
			i := strings.Index(line, "\\x")
			if len(line) == 0 || i == -1 {
				break
			}
			line = line[:i] + "X" + line[i+4:]
		}
		memoryCount += len(line)
	}
	return stringCodeCount - memoryCount
}

func part2(input string) int {
	stringCodeCount := 0
	memoryCount := 0
	for line := range strings.SplitSeq(input, "\n") {
		if len(line) < 1 {
			continue
		}
		stringCodeCount += len(line)

		line = strings.ReplaceAll(line, "\\", "\\\\")
		line = strings.ReplaceAll(line, "\"", "\\\"")
		line = "\"" + line + "\""
		memoryCount += len(line)
	}
	return memoryCount - stringCodeCount
}
