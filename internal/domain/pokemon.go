// Package domain contains the core business logic and domain models for the Pokedex.
// It provides Pokemon models, catch mechanics, and Pokedex collection management with thread-safe operations.
package domain

import (
	"fmt"
	"math/rand"

	"github.com/mmatz-101/pokedexcli/internal/pokeapi"
)

// Pokemon represents a Pokemon in the user's Pokedex
type Pokemon struct {
	Name           string
	Height         int
	Weight         int
	BaseExperience int
	Stats          []Stat
	Types          []Type
}

// Stat represents a Pokemon stat
type Stat struct {
	Name     string
	BaseStat int
}

// Type represents a Pokemon type
type Type struct {
	Name string
}

// NewPokemonFromAPI converts an API response to a domain Pokemon
func NewPokemonFromAPI(apiPokemon *pokeapi.PokemonDetail) *Pokemon {
	return &Pokemon{
		Name:           apiPokemon.Name,
		Height:         apiPokemon.Height,
		Weight:         apiPokemon.Weight,
		BaseExperience: apiPokemon.BaseExperience,
		Stats:          convertStats(apiPokemon.Stats),
		Types:          convertTypes(apiPokemon.Types),
	}
}

func convertStats(apiStats []struct {
	BaseStat int `json:"base_stat"`
	Stat     struct {
		Name string `json:"name"`
	} `json:"stat"`
},
) []Stat {
	stats := make([]Stat, len(apiStats))
	for i, s := range apiStats {
		stats[i] = Stat{
			Name:     s.Stat.Name,
			BaseStat: s.BaseStat,
		}
	}
	return stats
}

func convertTypes(apiTypes []struct {
	Type struct {
		Name string `json:"name"`
	} `json:"type"`
},
) []Type {
	types := make([]Type, len(apiTypes))
	for i, t := range apiTypes {
		types[i] = Type{
			Name: t.Type.Name,
		}
	}
	return types
}

// CalculateCatchChance determines the probability of catching this Pokemon
func (p *Pokemon) CalculateCatchChance() int {
	// Simple formula: harder pokemon (higher-exp) = lower catch rate
	// For example:
	// baseExp 50 -> 80% catch chance
	// baseExp 150 -> 50% catch chance
	// baseExp 300 -> 20% catch chance

	chance := 100 - (p.BaseExperience / 5)

	// Clamp between 10%-90%
	if chance < 10 {
		return 10
	}
	if chance > 90 {
		return 90
	}
	return chance
}

// AttemptCatch tries to catch this Pokemon and returns true if successful
func (p *Pokemon) AttemptCatch() bool {
	catchChance := p.CalculateCatchChance()
	roll := rand.Intn(100) // 0-99
	return roll < catchChance
}

// String returns a formatted string representation of the Pokemon
func (p *Pokemon) String() string {
	result := fmt.Sprintf("Name: %s\n", p.Name)
	result += fmt.Sprintf("Height: %d\n", p.Height)
	result += fmt.Sprintf("Weight: %d\n", p.Weight)
	result += "Stats:\n"
	for _, s := range p.Stats {
		result += fmt.Sprintf("  -%s: %d\n", s.Name, s.BaseStat)
	}
	result += "Types\n"
	for _, t := range p.Types {
		result += fmt.Sprintf("  - %s\n", t.Name)
	}
	return result
}
