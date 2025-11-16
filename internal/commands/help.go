package commands

import (
	"fmt"
	"os"
)

// HelpCommand displays available commands
type HelpCommand struct{}

func (c *HelpCommand) Name() string {
	return "help"
}

func (c *HelpCommand) Description() string {
	return "Display a help message"
}

func (c *HelpCommand) Execute(ctx *Context, _ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	// Get all commands from the registry
	registry := GetAllCommands()
	for _, cmd := range registry.All() {
		fmt.Printf("%s: %s\n", cmd.Name(), cmd.Description())
	}

	return nil
}

// ExitCommand exits the application
type ExitCommand struct{}

func (c *ExitCommand) Name() string {
	return "exit"
}

func (c *ExitCommand) Description() string {
	return "Exit the Pokedex"
}

func (c *ExitCommand) Execute(_ *Context, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
