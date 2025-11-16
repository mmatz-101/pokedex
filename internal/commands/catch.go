package commands

import (
	"fmt"

	"github.com/mmatz-101/pokedexcli/internal/domain"
)

// CatchCommand attempts to catch a Pokemon
type CatchCommand struct{}

func (c *CatchCommand) Name() string {
	return "catch"
}

func (c *CatchCommand) Description() string {
	return "Try to catch a pokemon"
}

func (c *CatchCommand) Execute(ctx *Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: catch <pokemon>")
	}

	pokemonName := args[0]

	// Fetch Pokemon details from API
	pokemonDetail, err := ctx.APIClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	// Convert to domain model
	pokemon := domain.NewPokemonFromAPI(pokemonDetail)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	// Attempt to catch
	if pokemon.AttemptCatch() {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		ctx.Pokedex.Catch(pokemon)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}
