package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Println("Usage: count_words <input_file_path>")
		return
	}
	filePath := os.Args[1]
	fmt.Println("Reading text: ", filePath)
	file, exists := os.Open(filePath)
	if exists != nil {
		fmt.Println("Error with file reading: ", exists)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	tokensMap := make(map[string]int)
	for scanner.Scan() {
		words := strings.Fields(scanner.Text())

		for _, word := range words {
			token := strings.Map(func(r rune) rune {
				if r == ',' || r == '.' {
					return -1
				}
				return unicode.ToLower(r)
			}, word)
			count, exists := tokensMap[token]
			if !exists {
				tokensMap[token] = 1
			} else {
				tokensMap[token] = count + 1
			}
		}

	}

	if err := scanner.Err(); err != nil {
		fmt.Println("File read failed", err)
	}

	fmt.Println("Tokens count: ")
	for k, val := range tokensMap {
		fmt.Println(k, ":", val)
	}

	fmt.Println("Всего слов используется: ", len(tokensMap))
}
