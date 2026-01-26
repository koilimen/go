package main

import (
	"bufio"
	"fmt"
	"os"
)

type Addres struct {
	Name   string
	Addres string
}

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Hi! This is an address book app. Please, choose what do you want.")
	printPrompt()
	var addresBook []Addres

	if scanner.Scan() {
		input := scanner.Text()
		switch input {
		case "1":
			for _, a := range addresBook {

			}
		case "2":
			var addr Addres
			addr.Name = readString(scanner, "Name: ")
			addr.Addres = readString(scanner, "Addres: ")
			addresBook = append(addresBook, addr)
			fmt.Println("Done! What's next?")
			printPrompt()
		default:
			fmt.Println("Oops. Wrong input. Try again.")
		}
	}

}

func printPrompt() {
	fmt.Println("1. Print rows (paged by 10 items)")
	fmt.Println("2. Add new row")
	fmt.Print("$: ")
}

func readString(scanner *bufio.Scanner, prompt string) string {
	fmt.Println(prompt)
	if scanner.Scan() {
		return scanner.Text()
	}
	return ""
}
