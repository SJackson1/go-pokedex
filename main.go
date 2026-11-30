package main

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
				name: "mapb",
				description: "Lists last location areas page",
				callback: commandMapb,
			},
		},
		nextUrl:     nil,
		previousUrl: nil,
	}

	startRepl(&defaultConfig)
}
