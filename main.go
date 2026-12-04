package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Can you guess the number? Hint: It's between 0 and 100")

	correct := rand.Int64N(101) // from 0 to 100 inclusive
	scanner := bufio.NewScanner(os.Stdin)
	guesses := [10]int64{}

	for i := range guesses {
		scanner.Scan()
		if err := scanner.Err(); err != nil {
			panic("Error: failed to read input")
		}
		guess := strings.TrimSpace(scanner.Text())

		guessInt, err := strconv.ParseInt(guess, 10, 64)
		if err != nil {
			fmt.Println("Error: your guess must be 0 or greater")
			continue
		}

		switch {
		case guessInt < correct:
			fmt.Println("Higher")
		case guessInt > correct:
			fmt.Println("Lower")
		case guessInt == correct:
			fmt.Println("Correct!")
			return
		}

		guesses[i] = guessInt
	}

	fmt.Printf("Game over! Your guesses: %v", guesses)
}
