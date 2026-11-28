package main

import "fmt"

func commandHelp() error {
	supportedCommands := getCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, element := range supportedCommands {
		fmt.Printf("%s: %s\n", element.name, element.description)
	}
	return nil
}
