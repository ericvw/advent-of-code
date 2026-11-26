package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Direction int

const (
	DirectionLeft Direction = iota
	DirectionRight
)

type Rotation struct {
	Direction Direction
	Distance  int
}

func parseDirection(raw byte) Direction {
	switch raw {
	case 'L':
		return DirectionLeft
	case 'R':
		return DirectionRight
	default:
		panic(fmt.Sprintf("invalid direction %q", raw))
	}
}

type Dial struct {
	Arrow int
	Max   int
}

func NewDial() Dial {
	return Dial{
		Arrow: 50,
		Max:   99,
	}
}

func (s *Dial) Rotate(r Rotation) int {
	n := s.Max + 1

	pos := s.Arrow
	if r.Direction == DirectionLeft {
		// Mirror dial for positive counting.
		pos = (n - pos) % n
	}

	pos += r.Distance
	crossZero := pos / n
	pos %= n

	if r.Direction == DirectionLeft {
		// Mirror dial back.
		pos = (n - pos) % n
	}

	s.Arrow = pos

	return crossZero
}

func countZeros(rotations []Rotation) (atZero, crossZero int) {
	dial := NewDial()
	for _, r := range rotations {
		crossZero += dial.Rotate(r)
		if dial.Arrow == 0 {
			atZero++
		}
	}

	return atZero, crossZero
}

func main() {
	var rotations []Rotation

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		dist, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}

		rotations = append(rotations, Rotation{
			Direction: parseDirection(line[0]),
			Distance:  dist,
		})
	}

	err := scanner.Err()
	if err != nil {
		panic(err)
	}

	atZero, crossZero := countZeros(rotations)
	fmt.Println("Part 1:", atZero)
	fmt.Println("Part 2:", crossZero)
}
