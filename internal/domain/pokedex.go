package domain

import (
	"fmt"
	"sync"
)

// Pokedex manages a collection of caught Pokemon
type Pokedex struct {
	caught map[string]*Pokemon
	mu     sync.RWMutex
}

// NewPokedex creates a new empty Pokedex
func NewPokedex() *Pokedex {
	return &Pokedex{
		caught: make(map[string]*Pokemon),
	}
}

// Catch adds a Pokemon to the Pokedex
func (p *Pokedex) Catch(pokemon *Pokemon) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.caught[pokemon.Name] = pokemon
}

// Get retrieves a Pokemon from the Pokedex by name
func (p *Pokedex) Get(name string) (*Pokemon, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	pokemon, exists := p.caught[name]
	return pokemon, exists
}

// List returns all caught Pokemon names
func (p *Pokedex) List() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	names := make([]string, 0, len(p.caught))
	for name := range p.caught {
		names = append(names, name)
	}
	return names
}

// Has checks if a Pokemon has been caught
func (p *Pokedex) Has(name string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	_, exists := p.caught[name]
	return exists
}

// Count returns the number of caught Pokemon
func (p *Pokedex) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.caught)
}

// String returns a formatted list of all caught Pokemon
func (p *Pokedex) String() string {
	names := p.List()
	if len(names) == 0 {
		return "Your Pokedex is empty!"
	}

	result := "Your pokemon:\n"
	for _, name := range names {
		result += fmt.Sprintf("  - %s\n", name)
	}
	return result
}
