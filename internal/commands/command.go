// Package commands implements the command pattern for all CLI commands.
// It provides a Command interface, Registry for command lookup, and Context for sharing resources across commands.
package commands

import (
	"github.com/mmatz-101/pokedexcli/internal/domain"
	"github.com/mmatz-101/pokedexcli/internal/pokeapi"
)

// Command represents a CLI command
type Command interface {
	Name() string
	Description() string
	Execute(ctx *Context, args []string) error
}

// Context provides access to shared resources for commands
type Context struct {
	APIClient   *pokeapi.Client
	Pokedex     *domain.Pokedex
	PagingState *PagingState
}

// PagingState tracks pagination for the map commands
type PagingState struct {
	NextURL     string
	PreviousURL string
}

// NewContext creates a new command context
func NewContext(apiClient *pokeapi.Client, pokedex *domain.Pokedex) *Context {
	return &Context{
		APIClient:   apiClient,
		Pokedex:     pokedex,
		PagingState: &PagingState{},
	}
}

// Registry holds all available commands
type Registry struct {
	commands map[string]Command
}

// NewRegistry creates a new command registry
func NewRegistry() *Registry {
	return &Registry{
		commands: make(map[string]Command),
	}
}

// Register adds a command to the registry
func (r *Registry) Register(cmd Command) {
	r.commands[cmd.Name()] = cmd
}

// Get retrieves a command by name
func (r *Registry) Get(name string) (Command, bool) {
	cmd, exists := r.commands[name]
	return cmd, exists
}

// All returns all registered commands
func (r *Registry) All() map[string]Command {
	return r.commands
}

// GetAllCommands creates and returns a registry with all commands
func GetAllCommands() *Registry {
	registry := NewRegistry()

	registry.Register(&HelpCommand{})
	registry.Register(&ExitCommand{})
	registry.Register(&MapCommand{})
	registry.Register(&MapBackCommand{})
	registry.Register(&ExploreCommand{})
	registry.Register(&CatchCommand{})
	registry.Register(&InspectCommand{})
	registry.Register(&PokedexCommand{})

	return registry
}
