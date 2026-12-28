package main

import (
	_ "embed"
  "fmt"

	"github.com/jhocevar/advent-of-code/util"
)

//go:embed input.txt
var input string

func main() {
	ans := util.RunPart(part1, part2, input)
	fmt.Println(ans)
}

func part1(input string) int {
  return 0
}

func part2(input string) int {
  return 0
}
