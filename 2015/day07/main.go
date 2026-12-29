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

func processInstructions(instruction string, inputC chan string, wires map[string]int) {
	phrase := strings.Split(instruction, " -> ")
	in := phrase[0]
	target := phrase[1]

	inputs := strings.Split(in, " ")
	switch len(inputs) {
	// Sraight value assigned
	case 1:
		val, err := strconv.Atoi(in)
		if err != nil {
			if _, ok := wires[in]; ok {
				wires[target] = wires[in]
				break
			} else {
				inputC <- instruction
				return
			}
		}
		wires[target] = val
		// NOT
	case 2:
		inputWire, ok := wires[inputs[1]]
		if ok {
			wires[target] = int(^uint16(inputWire))
		} else {
			inputC <- instruction
			return
		}
	// LSHIFT, RSHIFT, AND, OR
	case 3:
		inputA, operation, inputB := inputs[0], inputs[1], inputs[2]
		num, err := strconv.Atoi(inputA)
		if err == nil {
			wires[inputA] = num
		}
		if _, ok := wires[inputA]; !ok {
			inputC <- instruction
			return
		}
		if operation == "AND" || operation == "OR" {
			num, err := strconv.Atoi(inputB)
			if err == nil {
				wires[inputB] = num
			}
			if _, ok := wires[inputB]; !ok {
				inputC <- instruction
				return
			}
		}
		switch operation {
		case "AND":
			wires[target] = wires[inputA] & wires[inputB]
		case "OR":
			wires[target] = wires[inputA] | wires[inputB]
		case "LSHIFT":
			amt, _ := strconv.Atoi(inputB)
			wires[target] = wires[inputA] << amt
		case "RSHIFT":
			amt, _ := strconv.Atoi(inputB)
			wires[target] = wires[inputA] >> amt
		}
	}
}

func part1(input string) int {
	wires := map[string]int{}
	instructionsChannel := make(chan string, 1000)
	for instruction := range strings.SplitSeq(input, "\n") {
		if len(instruction) < 1 {
			continue
		}
		instructionsChannel <- instruction
	}

	loop := true
	for loop {
		select {
		case instruction, ok := <-instructionsChannel:
			if !ok {
				break
			}
			processInstructions(instruction, instructionsChannel, wires)
		default:
			loop = false
		}
	}

	// fmt.Println(wires)
	return wires["a"]
}

func part2(input string) int {
	wires := map[string]int{}
	originalInstructions := []string{}
	instructionsChannel := make(chan string, 1000)
	for instruction := range strings.SplitSeq(input, "\n") {
		if len(instruction) < 1 {
			continue
		}
		instructionsChannel <- instruction
		originalInstructions = append(originalInstructions, instruction)
	}

	loop := true
	for loop {
		select {
		case instruction, ok := <-instructionsChannel:
			if ok {
				processInstructions(instruction, instructionsChannel, wires)
			}
		default:
			loop = false
		}
	}

	a := wires["a"]
	wires = map[string]int{}
	wires["b"] = a

	for _, instruction := range originalInstructions {
		instructionsChannel <- instruction
	}

	loop = true
	for loop {
		select {
		case instruction, ok := <-instructionsChannel:
			if ok {
				if strings.HasSuffix(instruction, "-> b") {
					continue
				}
				processInstructions(instruction, instructionsChannel, wires)
			}
		default:
			loop = false
		}
	}

	// fmt.Println(wires)
	return wires["a"]
}
