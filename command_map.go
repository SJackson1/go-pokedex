package main

import (
	"encoding/json"
	"fmt"

	"github.com/SJackson1/go-pokedex/internal/pokeapi"
)

type Area struct {
	Name string
	Url  string
}

type Location struct {
	Count    int
	Next     *string
	Previous *string
	Results  []Area
}

func commandMap(cfg *config, param string) error {
	url := "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	if cfg.nextUrl != nil {
		url = *cfg.nextUrl
	}

	data, exists := cfg.dataCache.Get(url)
	if exists {
		locations, err := decodeMapJSON(data)
		if err != nil {
			return err
		}
		for i := 0; i < len(locations.Results); i++ {
			fmt.Println(locations.Results[i].Name)
		}

		cfg.nextUrl = locations.Next
		cfg.previousUrl = locations.Previous
		return nil
	}
	data, err := pokeapi.MapAPIGet(url)
	if err != nil {
		return err
	}
	cfg.dataCache.Add(url, data)

	locations, err := decodeMapJSON(data)
	if err != nil {
		return err
	}
	for i := 0; i < len(locations.Results); i++ {
		fmt.Println(locations.Results[i].Name)
	}

	cfg.nextUrl = locations.Next
	cfg.previousUrl = locations.Previous
	return nil
}

func commandMapb(cfg *config, param string) error {

	if cfg.previousUrl == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	data, exists := cfg.dataCache.Get(*cfg.previousUrl)
	if exists {
		locations, err := decodeMapJSON(data)
		if err != nil {
			return err
		}
		for i := 0; i < len(locations.Results); i++ {
			fmt.Println(locations.Results[i].Name)
		}

		cfg.nextUrl = locations.Next
		cfg.previousUrl = locations.Previous
		return nil
	}

	data, err := pokeapi.MapAPIGet(*cfg.previousUrl)
	if err != nil {
		return err
	}
	cfg.dataCache.Add(*cfg.previousUrl, data)
	locations, err := decodeMapJSON(data)
	if err != nil {
		return err
	}
	for i := 0; i < len(locations.Results); i++ {
		fmt.Println(locations.Results[i].Name)
	}

	cfg.nextUrl = locations.Next
	cfg.previousUrl = locations.Previous
	return nil
}

func decodeMapJSON(data []byte) (Location, error) {
	var locations Location
	if err := json.Unmarshal(data, &locations); err != nil {
		return Location{}, err
	}
	return locations, nil
}
