package commands

import (
	"fmt"
)

// MapCommand displays the next 20 location areas
type MapCommand struct{}

func (c *MapCommand) Name() string {
	return "map"
}

func (c *MapCommand) Description() string {
	return "select 20 location-area"
}

func (c *MapCommand) Execute(ctx *Context, _ []string) error {
	url := ctx.PagingState.NextURL

	result, err := ctx.APIClient.GetLocationAreas(url)
	if err != nil {
		return err
	}

	for _, location := range result.Results {
		fmt.Println(location.Name)
	}

	ctx.PagingState.NextURL = result.Next
	ctx.PagingState.PreviousURL = result.Previous

	return nil
}

// MapBackCommand displays the previous 20 location areas
type MapBackCommand struct{}

func (c *MapBackCommand) Name() string {
	return "mapb"
}

func (c *MapBackCommand) Description() string {
	return "previous 20 location-area"
}

func (c *MapBackCommand) Execute(ctx *Context, _ []string) error {
	if ctx.PagingState.PreviousURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	result, err := ctx.APIClient.GetLocationAreas(ctx.PagingState.PreviousURL)
	if err != nil {
		return err
	}

	for _, location := range result.Results {
		fmt.Println(location.Name)
	}

	ctx.PagingState.NextURL = result.Next
	ctx.PagingState.PreviousURL = result.Previous

	return nil
}
