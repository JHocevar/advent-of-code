package util

import (
	"flag"
	"log"
)

func RunPart[I any](part1 func(I) int, part2 func(I) int, input I) int {
	part := flag.Int("part", 1, "Which part of the question to run")
	flag.Parse()

	var ans int
	switch *part {
	case 1:
		ans = part1(input)
	case 2:
		ans = part2(input)
	default:
		log.Fatal("Part must be 1 or 2")
	}

	return ans
}
