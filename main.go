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
		},
	}

	startRepl(&defaultConfig)
}
