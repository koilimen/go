package main

import (
	"bufio"
	"fmt"
	"os"
    "math/rand"
	"strings"
	"strconv"
)

func main() {
	guessedNumber := rand.Intn(101)
	var input int
	reader := bufio.NewScanner(os.Stdin)

	fmt.Println("Hello! I've guessed a number from 0 to 100. Guess it! ")
	fmt.Print("$: ")
	correct := false
	for !correct {

		if reader.Scan() {
			strInput := strings.TrimSpace(reader.Text())
			inp, err := strconv.Atoi(strInput)
			input = inp
			if err != nil {
				fmt.Println("You must type number!");
			}
		}

		correct = input == guessedNumber
		if correct {
			fmt.Println( "Correct")
			return
		}else {
			var lessOrMore string = "less"
			if input < guessedNumber {
				lessOrMore = "more"
			} else {
				lessOrMore = "less"
			}
			fmt.Printf( "My number is %s, try again\n", lessOrMore)
			fmt.Print("$: ")

		}
	}

}