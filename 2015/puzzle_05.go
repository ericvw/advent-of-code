//go:build ignore

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)

func hasAtLeast3Vowels(s []byte) bool {
	count := 0
	for _, c := range s {
		switch c {
		case 'a', 'e', 'i', 'o', 'u':
			count++
		}
		if count >= 3 {
			return true
		}
	}

	return false
}

func hasRepeatLetter(s []byte) bool {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == s[i+1] {
			return true
		}
	}

	return false
}

var badStrings = [][]byte{[]byte("ab"), []byte("cd"), []byte("pq"), []byte("xy")}

func isNice(s []byte) bool {
	return !containsStrings(s, badStrings) && hasAtLeast3Vowels(s) && hasRepeatLetter(s)
}

func containsStrings(s []byte, offendingStrings [][]byte) bool {
	for _, badString := range offendingStrings {
		if bytes.Contains(s, badString) {
			return true
		}
	}

	return false
}

func countNice(textfile [][]byte) int {
	count := 0

	for _, line := range textfile {
		if isNice(line) {
			count++
		}
	}

	return count
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var textFile [][]byte
	for scanner.Scan() {
		textFile = append(textFile, bytes.Clone(scanner.Bytes()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", countNice(textFile))
	fmt.Println("Part 2:")
}
