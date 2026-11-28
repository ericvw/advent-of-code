package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type IDRange struct {
	Start int
	End   int
}

func main() {
	var ranges []IDRange

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	for field := range strings.SplitSeq(strings.TrimSpace(string(data)), ",") {
		var r IDRange
		_, err := fmt.Sscanf(field, "%d-%d", &r.Start, &r.End)
		if err != nil {
			panic(err)
		}

		ranges = append(ranges, r)
	}

	fmt.Println(len(ranges), ranges[0], ranges[len(ranges)-1])
	fmt.Println("Part 1:")
	fmt.Println("Part 2:")
}
