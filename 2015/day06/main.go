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

type Action int

const (
	ON Action = iota
	OFF
	TOGGLE
)

type Command struct {
	action Action
	startX int
	startY int
	endX   int
	endY   int
}

func extractCoords(input string) *Command {
	command := &Command{}
	withoutPrefix := ""
	switch {
	case strings.HasPrefix(input, "turn on"):
		withoutPrefix = strings.Replace(input, "turn on ", "", 1)
		command.action = ON
	case strings.HasPrefix(input, "turn off"):
		withoutPrefix = strings.Replace(input, "turn off ", "", 1)
		command.action = OFF
	case strings.HasPrefix(input, "toggle"):
		withoutPrefix = strings.Replace(input, "toggle ", "", 1)
		command.action = TOGGLE
	}
	segments := strings.Split(withoutPrefix, " ")
	starting := strings.Split(segments[0], ",")
	command.startX, _ = strconv.Atoi(starting[0])
	command.startY, _ = strconv.Atoi(starting[1])
	ending := strings.Split(segments[2], ",")
	command.endX, _ = strconv.Atoi(ending[0])
	command.endY, _ = strconv.Atoi(ending[1])

	return command
}

func part1(input string) int {
	lights := [1000][1000]bool{}
	for instruction := range strings.SplitSeq(input, "\n") {
		if len(instruction) < 1 {
			continue
		}
		command := extractCoords(instruction)
		for x := command.startX; x <= command.endX; x++ {
			for y := command.startY; y <= command.endY; y++ {
				switch command.action {
				case ON:
					lights[x][y] = true
				case OFF:
					lights[x][y] = false
				case TOGGLE:
					lights[x][y] = !lights[x][y]
				}
			}
		}
	}
	count := 0
	for x := range 1000 {
		for y := range 1000 {
			if lights[x][y] {
				count += 1
			}
		}
	}
	return count
}

func part2(input string) int {
	lights := [1000][1000]int{}
	for instruction := range strings.SplitSeq(input, "\n") {
		if len(instruction) < 1 {
			continue
		}
		command := extractCoords(instruction)
		for x := command.startX; x <= command.endX; x++ {
			for y := command.startY; y <= command.endY; y++ {
				switch command.action {
				case ON:
					lights[x][y] += 1
				case OFF:
					lights[x][y] -= 1
					if lights[x][y] < 0 {
						lights[x][y] = 0
					}
				case TOGGLE:
					lights[x][y] += 2
				}
			}
		}
	}
	count := 0
	for x := range 1000 {
		for y := range 1000 {
			count += lights[x][y]
		}
	}
	return count
}
