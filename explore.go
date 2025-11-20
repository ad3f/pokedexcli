package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type LocationAreaResp struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	PokemonEncounters    []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (c *PokeapiClient) GetLocationArea(areaName string, cache *Cache) (LocationAreaResp, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + areaName + "/"

	// Check cache first
	if cacheData, found := cache.Get(url); found {
		fmt.Println("Using cached data...")
		locationAreaResp := LocationAreaResp{}
		err := json.Unmarshal(cacheData, &locationAreaResp)
		if err != nil {
			return LocationAreaResp{}, err
		}
		return locationAreaResp, nil
	}

	fmt.Println("Making API request...")

	// Add timeout to the client if not set
	if c.httpClient == nil {
		c.httpClient = &http.Client{
			Timeout: 10 * time.Second,
		}
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return LocationAreaResp{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return LocationAreaResp{}, fmt.Errorf("location area '%s' not found", areaName)
	}
	
	if resp.StatusCode > 399 {
		return LocationAreaResp{}, fmt.Errorf("bad status code: %v", resp.StatusCode)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaResp{}, err
	}

	// Add to cache before unmarshaling
	cache.Add(url, dat)

	locationAreaResp := LocationAreaResp{}
	err = json.Unmarshal(dat, &locationAreaResp)
	if err != nil {
		return LocationAreaResp{}, err
	}

	return locationAreaResp, nil
}

func commandExplore(cfg *Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("explore command requires a location area name")
	}

	areaName := args[0]
	fmt.Printf("Exploring %s...\n", areaName)

	locationArea, err := cfg.PokeapiClient.GetLocationArea(areaName, cfg.Cache)
	if err != nil {
		return err
	}

	fmt.Printf("Found %d Pokemon in %s:\n", len(locationArea.PokemonEncounters), locationArea.Name)
	for _, encounter := range locationArea.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}
