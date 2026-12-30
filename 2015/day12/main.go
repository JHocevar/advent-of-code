package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"slices"

	"github.com/jhocevar/advent-of-code/util"
)

//go:embed input.txt
var input string

func main() {
	ans := util.RunPart(part1, part2, input)
	fmt.Println(ans)
}

func getSum[K comparable, V any](data iter.Seq2[K, V]) int {
	sum := 0
	hasRed := false
	for k, v := range data {
		switch v := any(v).(type) {
		case float64:
			sum += int(v)
		case map[string]any:
			sum += getSum(maps.All(v))
		case string:
			if _, ok := any(k).(string); ok {
				if v == "red" {
					hasRed = true
				}
			}
			continue
		case []any:
			sum += getSum(slices.All(v))
		default:
			fmt.Printf("Unknown type %T\n", v)
		}
	}

	if hasRed {
		return 0
	}
	return sum
}

func part1(input string) int {
	var data map[string]any
	json.Unmarshal([]byte(input), &data)

	return getSum(maps.All(data))
}

func part2(input string) int {
	return 0
}
