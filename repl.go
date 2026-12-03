package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/SJackson1/go-pokedex/internal/pokecache"
)

type config struct {
	commandRegistry map[string]cliCommand
	nextUrl         *string
	previousUrl     *string
	mapCache        *pokecache.Cache
	mapPokemonCache *pokecache.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokédex >")
		var param string
		scanner.Scan()
		inputSlice := cleanInput(scanner.Text())
		if len(inputSlice) > 1 {
			param = string(inputSlice[1])
		} else {
			param = ""
		}

		command, exist := cfg.commandRegistry[inputSlice[0]]
		if exist != true {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(cfg, param)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func cleanInput(text string) []string {
	cleanedStrings := make([]string, 0)

	alteredText := strings.ToLower(text)
	alteredText = strings.TrimSpace(alteredText)
	cleanedStrings = strings.Fields(alteredText)
	return cleanedStrings
}
