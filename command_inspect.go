package main

import "fmt"

func commandInspect(cfg *config, name string) error {
	if name == "" {
		return fmt.Errorf("Usage: inspect <pokemon>")
	}
	pokemon, exists := cfg.pokedex[name]
	if !exists {
		return fmt.Errorf("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", pokemon.Name, pokemon.Height, pokemon.Weight)
	for i := 0; i < len(pokemon.Stats); i++ {
		fmt.Printf("  -%s: %d\n", pokemon.Stats[i].Stat.Name, pokemon.Stats[i].BaseStat)
	}
	fmt.Println("Types:")
	for i := 0; i < len(pokemon.Types); i++ {
		fmt.Printf("  - %s\n", pokemon.Types[i].Type.Name)
	}
	return nil
}
