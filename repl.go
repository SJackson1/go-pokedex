package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokédex >")
		scanner.Scan()
		inputSlice := cleanInput(scanner.Text())
		fmt.Printf("Your command was: %s\n", inputSlice[0])
	}
}

func cleanInput(text string) []string {
	cleanedStrings := make([]string, 0)

	alteredText := strings.ToLower(text)
	alteredText = strings.TrimSpace(alteredText)
	cleanedStrings = strings.Fields(alteredText)
	return cleanedStrings
}
