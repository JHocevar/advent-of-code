package reference

import (
	"fmt"
	"math"
	"slices"
)

type Entry struct {
	distance int
	name     string
}

func shortestPath(input map[string]map[string]int, source string, destination string) int {
	shortestPaths := make(map[string]int)
	queue := []Entry{}
	for node := range input {
		shortestPaths[node] = math.MaxInt
	}

	shortestPaths[source] = 0
	queue = append(queue, Entry{
		distance: 0,
		name:     source,
	})

	for len(queue) > 0 {
		smallest := queue[0]
		fmt.Println("processing", smallest)
		for _, item := range queue {
			if item.distance < smallest.distance {
				smallest = item
			}
		}
		index := slices.Index(queue, smallest)
		queue = slices.Delete(queue, index, index+1)
		if smallest.distance > shortestPaths[smallest.name] {
			continue
		}
		shortestPaths[smallest.name] = smallest.distance
		for name := range input[smallest.name] {
			queue = append(queue, Entry{
				distance: shortestPaths[smallest.name] + input[name][smallest.name],
				name:     name,
			})
		}
	}
	return shortestPaths[destination]
}
