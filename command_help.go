package main

import "fmt"

func commandHelp(cfg *config, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, element := range cfg.commandRegistry {
		fmt.Printf("%s: %s\n", element.name, element.description)
	}
	return nil
}
