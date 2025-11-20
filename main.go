package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	// Initialize configuration with cache (5 minute cache duration)
	cache := NewCache(5 * time.Minute)
	cfg := &Config{
		PokeapiClient: PokeapiClient{
			httpClient: &http.Client{},
		},
		Cache: cache,
		Pokedex: make(map[string]Pokemon), // Initialize empty Pokedex
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		// This blocks and waits for user input
		scanner.Scan()
		input := scanner.Text()

		// Clean the input
		cleaned := cleanInput(input)

		// If no input, continue to next iteration
		if len(cleaned) == 0 {
			continue
		}

		// Get the command name
		commandName := cleaned[0]

		// Look up the command in the registry
		command, exists := getCommands()[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		// Execute the command with config
		err := command.callback(cfg, cleaned[1:]...)
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}
