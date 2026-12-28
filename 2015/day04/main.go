package main

import (
	"crypto/md5"
	_ "embed"
	"encoding/hex"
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

func part1(input string) int {
	i := 0
	for {
		x := md5.Sum([]byte(input + strconv.Itoa(i)))
		s := hex.EncodeToString(x[:])
		if strings.HasPrefix(s, "00000") {
			return i
		}
		i += 1
	}
}

func part2(input string) int {
	i := 0
	for {
		x := md5.Sum([]byte(input + strconv.Itoa(i)))
		s := hex.EncodeToString(x[:])
		if strings.HasPrefix(s, "000000") {
			return i
		}
		i += 1
	}
}
