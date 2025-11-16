package commands

import (
	"fmt"
)

// ExploreCommand explores Pokemon in a given location
type ExploreCommand struct{}

func (c *ExploreCommand) Name() string {
	return "explore"
}

func (c *ExploreCommand) Description() string {
	return "Explore the pokemon in a given location"
}

func (c *ExploreCommand) Execute(ctx *Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: explore <location-name>")
	}

	locationName := args[0]
	fmt.Printf("Exploring %s\n...", locationName)

	locationDetail, err := ctx.APIClient.GetLocationArea(locationName)
	if err != nil {
		return err
	}

	fmt.Println("Found pokemon:")
	for _, encounter := range locationDetail.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}
