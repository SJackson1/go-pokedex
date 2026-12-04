package main

import "fmt"

func commandPokedex(cfg *config, _ string) error {
	pokedexSize := len(cfg.pokedex)

	if pokedexSize == 0 {
		fmt.Println("you have no pokedex entries")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for key, _ := range cfg.pokedex {
		fmt.Printf("  - %s\n", key)
	}
	return nil
}
