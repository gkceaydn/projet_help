package main

import (
	"fmt"

	"github.com/texttheater/golang-levenshtein/levenshtein"
)

func main() {
	hello := "Hello"
	world := "World"

	distance := levenshtein.DistanceForStrings([]rune(hello), []rune(world), levenshtein.DefaultOptionsWithSub)
	fmt.Printf("Distance between %q and %q: %d\n", hello, world, distance)
}
