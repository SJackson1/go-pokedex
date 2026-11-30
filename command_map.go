package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func commandMap(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	if cfg.nextUrl != nil {
		url = *cfg.nextUrl
	}
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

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

	var locations Location
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locations)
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

func commandMapb(cfg *config) error {

	if cfg.previousUrl == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	res, err := http.Get(*cfg.previousUrl)
	if err != nil {
		return err
	}
	defer res.Body.Close()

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

	var locations Location
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locations)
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
