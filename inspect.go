package main

import "fmt"

func commandInspect(cfg *Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("inspect command requires a Pokemon name")
	}

	pokemonName := args[0]

	// Check if Pokemon is in Pokedex
	pokemon, exists := cfg.Pokedex[pokemonName]
	if !exists {
		fmt.Printf("You have not caught %s\n", pokemonName)
		return nil
	}

	// Print Pokemon details
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	
	// Print stats
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Name, stat.BaseStat)
	}
	
	// Print types
	fmt.Println("Types:")
	for _, pokemonType := range pokemon.Types {
		fmt.Printf("  - %s\n", pokemonType.Name)
	}

	return nil
}
