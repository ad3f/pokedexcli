package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type LocationAreasResp struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func (c *PokeapiClient) ListLocationAreas(pageURL *string, cache *Cache) (LocationAreasResp, error) {
	url := "https://pokeapi.co/api/v2/location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	// Check cache first
	if cacheData, found := cache.Get(url); found {
		fmt.Println("Using cached data...")
		locationAreasResp := LocationAreasResp{}
		err := json.Unmarshal(cacheData, &locationAreasResp)
		if err != nil {
			return LocationAreasResp{}, err
		}
		
		c.NextURL = locationAreasResp.Next
		c.PrevURL = locationAreasResp.Previous
		return locationAreasResp, nil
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
		return LocationAreasResp{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 399 {
		return LocationAreasResp{}, fmt.Errorf("bad status code: %v", resp.StatusCode)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreasResp{}, err
	}

	// Add to cache before unmarshaling
	cache.Add(url, dat)

	locationAreasResp := LocationAreasResp{}
	err = json.Unmarshal(dat, &locationAreasResp)
	if err != nil {
		return LocationAreasResp{}, err
	}

	c.NextURL = locationAreasResp.Next
	c.PrevURL = locationAreasResp.Previous

	return locationAreasResp, nil
}

func commandMap(cfg *Config, args ...string) error {
	locationAreas, err := cfg.PokeapiClient.ListLocationAreas(cfg.NextLocationAreasURL, cfg.Cache)
	if err != nil {
		return err
	}

	cfg.NextLocationAreasURL = locationAreas.Next
	cfg.PrevLocationAreasURL = locationAreas.Previous

	for _, area := range locationAreas.Results {
		fmt.Println(area.Name)
	}

	return nil
}
