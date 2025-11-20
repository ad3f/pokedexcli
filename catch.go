package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
)

type PokemonResp struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Types          []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
}

func (c *PokeapiClient) GetPokemon(pokemonName string, cache *Cache) (PokemonResp, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName + "/"

	// Check cache first
	if cacheData, found := cache.Get(url); found {
		fmt.Println("Using cached data...")
		pokemonResp := PokemonResp{}
		err := json.Unmarshal(cacheData, &pokemonResp)
		if err != nil {
			return PokemonResp{}, err
		}
		return pokemonResp, nil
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
		return PokemonResp{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return PokemonResp{}, fmt.Errorf("pokemon '%s' not found", pokemonName)
	}

	if resp.StatusCode > 399 {
		return PokemonResp{}, fmt.Errorf("bad status code: %v", resp.StatusCode)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonResp{}, err
	}

	// Add to cache before unmarshaling
	cache.Add(url, dat)

	pokemonResp := PokemonResp{}
	err = json.Unmarshal(dat, &pokemonResp)
	if err != nil {
		return PokemonResp{}, err
	}

	return pokemonResp, nil
}

func commandCatch(cfg *Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("catch command requires a Pokemon name")
	}

	pokemonName := args[0]
	
	// Check if already caught
	if _, alreadyCaught := cfg.Pokedex[pokemonName]; alreadyCaught {
		fmt.Printf("You've already caught %s!\n", pokemonName)
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	// Get Pokemon data
	pokemonData, err := cfg.PokeapiClient.GetPokemon(pokemonName, cfg.Cache)
	if err != nil {
		return err
	}

	// Calculate catch probability based on base experience
	// Higher base experience = harder to catch
	catchProbability := calculateCatchProbability(pokemonData.BaseExperience)
	
	// Generate random number between 0 and 1
	rand.Seed(time.Now().UnixNano())
	randomValue := rand.Float64()

	if randomValue <= catchProbability {
		// Successfully caught!
		fmt.Printf("%s was caught!\n", pokemonName)
		fmt.Println("You may now use it in battle by typing its name when prompted.")
		
		// Add to Pokedex with all details
		cfg.Pokedex[pokemonName] = Pokemon{
			Name:           pokemonData.Name,
			BaseExperience: pokemonData.BaseExperience,
			Height:         pokemonData.Height,
			Weight:         pokemonData.Weight,
			Stats:          parseStats(pokemonData.Stats),
			Types:          parseTypes(pokemonData.Types),
		}
		
		// Optional: Print some stats
		fmt.Printf("Added to Pokedex: %s (Base Experience: %d)\n", 
			pokemonData.Name, pokemonData.BaseExperience)
	} else {
		// Failed to catch
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

// calculateCatchProbability returns a probability between 0 and 1
// Lower base experience = higher catch probability
func calculateCatchProbability(baseExp int) float64 {
	// Base experience typically ranges from ~20 (caterpie) to ~600 (legendaries)
	// We'll use a formula that gives reasonable probabilities:
	// - Low level Pokemon (baseExp < 100): 70-90% chance
	// - Medium level Pokemon (baseExp 100-300): 30-70% chance  
	// - High level Pokemon (baseExp > 300): 10-30% chance
	
	if baseExp < 50 {
		return 0.9 // 90% chance for very weak Pokemon
	} else if baseExp < 100 {
		return 0.7 // 70% chance for weak Pokemon
	} else if baseExp < 200 {
		return 0.5 // 50% chance for medium Pokemon
	} else if baseExp < 300 {
		return 0.3 // 30% chance for strong Pokemon
	} else {
		return 0.1 // 10% chance for very strong/legendary Pokemon
	}
}

// parseStats converts API stats to our Stat struct
func parseStats(apiStats []struct {
	BaseStat int `json:"base_stat"`
	Effort   int `json:"effort"`
	Stat     struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"stat"`
}) []Stat {
	stats := make([]Stat, len(apiStats))
	for i, apiStat := range apiStats {
		stats[i] = Stat{
			Name:     apiStat.Stat.Name,
			BaseStat: apiStat.BaseStat,
		}
	}
	return stats
}

// parseTypes converts API types to our Type struct
func parseTypes(apiTypes []struct {
	Slot int `json:"slot"`
	Type struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"type"`
}) []Type {
	types := make([]Type, len(apiTypes))
	for i, apiType := range apiTypes {
		types[i] = Type{
			Name: apiType.Type.Name,
		}
	}
	return types
}
