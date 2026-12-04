package main

import (
	"time"

	"github.com/SJackson1/go-pokedex/internal/pokecache"
)

func main() {
	defaultConfig := config{
		commandRegistry: map[string]cliCommand{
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
			"map": {
				name:        "map",
				description: "Lists next location areas page",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Lists last location areas page",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Lists location pokemon. Usage: explore <location>",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Attempts to catch specified pokemon. Usage: catch <pokemon>",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Displays information on caught pokemon. Usage: inspect <pokemon>",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Lists caught pokemon",
				callback:    commandPokedex,
			},
		},
		nextUrl:     nil,
		previousUrl: nil,
		dataCache:   pokecache.NewCache(10 * time.Minute),
		pokedex:     make(map[string]Pokemon),
	}

	startRepl(&defaultConfig)
}
