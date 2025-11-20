package main

import (
	"fmt"
	"net/http"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, ...string) error
}

type Config struct {
	PokeapiClient        PokeapiClient
	NextLocationAreasURL *string
	PrevLocationAreasURL *string
	Cache                *Cache
	Pokedex		     map[string]Pokemon
}

type Pokemon struct {
	Name           string
	BaseExperience int
	Height         int
	Weight         int
	Stats          []Stat
	Types          []Type
}

type Stat struct {
	Name      string
	BaseStat  int
}

type Type struct {
	Name string
}

type PokeapiClient struct {
	httpClient *http.Client
	NextURL    *string
	PrevURL    *string
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 location areas",
			callback:    commandMap,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area to see what Pokemon are there",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		},
		"pokedex": {
 			name:        "pokedex", 
    			description: "View all Pokemon you've caught",
    			callback:    commandPokedex,
		},
		"inspect": {
    			name:        "inspect",
    			description: "Inspect a caught Pokemon's details",
    			callback:    commandInspect,
		},
	}
}

func commandExit(cfg *Config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	commands := getCommands()
	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()

	return nil
}
