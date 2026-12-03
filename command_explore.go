package main

import (
	"encoding/json"
	"fmt"

	"github.com/SJackson1/go-pokedex/internal/pokeapi"
)

type AreaPokemon struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel int `json:"min_level"`
				MaxLevel int `json:"max_level"`
				Chance   int `json:"chance"`
				Method   struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				ConditionValues []interface{} `json:"condition_values"`
				PokemonDetails  interface{}   `json:"pokemon_details"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, location string) error {
	if location == ""{
		return fmt.Errorf("Usage: explore <location>")
	}
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", location)
	data, exists := cfg.mapPokemonCache.Get(url)
	if exists {
		pokemon, err := decodeExploreJSON(data)
		if err != nil {
			return err
		}
		for i := 0; i < len(pokemon.PokemonEncounters); i++ {
			fmt.Println(pokemon.PokemonEncounters[i].Pokemon.Name)
		}
		return nil
	}
	data, err := pokeapi.MapAPIGet(url)
	if err != nil {
		return fmt.Errorf("invalid location")
	}
	pokemon, err := decodeExploreJSON(data)
	if err != nil {
		return err
	}
	cfg.mapPokemonCache.Add(url,data)
	for i := 0; i < len(pokemon.PokemonEncounters); i++ {
		fmt.Println(pokemon.PokemonEncounters[i].Pokemon.Name)
	}
	return nil
}

func decodeExploreJSON(data []byte) (AreaPokemon, error) {
	var pokemon AreaPokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return AreaPokemon{}, err
	}
	return pokemon, nil
}
