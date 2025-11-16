// Package main is the entry point for the Pokedex CLI application.
// It wires together dependencies and starts the interactive REPL.
package main

import (
	"time"

	"github.com/mmatz-101/pokedexcli/internal/commands"
	"github.com/mmatz-101/pokedexcli/internal/domain"
	"github.com/mmatz-101/pokedexcli/internal/pokeapi"
	"github.com/mmatz-101/pokedexcli/internal/pokecache"
	"github.com/mmatz-101/pokedexcli/internal/repl"
)

func main() {
	// Initialize cache
	cache := pokecache.NewCache(5 * time.Second)

	// Initialize API client
	apiClient := pokeapi.NewClient("https://pokeapi.co/api/v2", cache)

	// Initialize Pokedex
	pokedex := domain.NewPokedex()

	// Initialize command registry
	registry := commands.GetAllCommands()

	// Create command context
	ctx := commands.NewContext(apiClient, pokedex)

	// Start REPL
	replInstance := repl.New(registry, ctx)
	replInstance.Start()
}
