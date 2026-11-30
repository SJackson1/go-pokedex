package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commandRegistry map[string]cliCommand
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func startRepl(cfg *config) {
	supportedCommands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokédex >")
		scanner.Scan()
		inputSlice := cleanInput(scanner.Text())
		command, exist := supportedCommands[inputSlice[0]]
		if exist != true {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(cfg)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exits the pokédex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Lists command descriptions",
			callback:    commandHelp,
		},
	}
}

func cleanInput(text string) []string {
	cleanedStrings := make([]string, 0)

	alteredText := strings.ToLower(text)
	alteredText = strings.TrimSpace(alteredText)
	cleanedStrings = strings.Fields(alteredText)
	return cleanedStrings
}
