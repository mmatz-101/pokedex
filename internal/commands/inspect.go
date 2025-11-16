package commands

import (
	"fmt"
)

// InspectCommand displays details about a caught Pokemon
type InspectCommand struct{}

func (c *InspectCommand) Name() string {
	return "inspect"
}

func (c *InspectCommand) Description() string {
	return "Inspect a caught pokemon"
}

func (c *InspectCommand) Execute(ctx *Context, args []string) error {
	if len(args) == 0 {
		fmt.Println("usage: inspect <pokemon> (must be caught first)")
		return nil
	}

	pokemonName := args[0]

	pokemon, exists := ctx.Pokedex.Get(pokemonName)
	if !exists {
		fmt.Println("You've not caught that pokemon")
		return nil
	}

	fmt.Print(pokemon.String())
	return nil
}

// PokedexCommand displays all caught Pokemon
type PokedexCommand struct{}

func (c *PokedexCommand) Name() string {
	return "pokedex"
}

func (c *PokedexCommand) Description() string {
	return "Inspect your pokedex"
}

func (c *PokedexCommand) Execute(ctx *Context, _ []string) error {
	fmt.Print(ctx.Pokedex.String())
	return nil
}
