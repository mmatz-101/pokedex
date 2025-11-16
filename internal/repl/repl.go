// Package repl implements the Read-Eval-Print Loop for the interactive CLI.
// It handles user input processing, command dispatch, and error display.
package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mmatz-101/pokedexcli/internal/commands"
)

// REPL represents the Read-Eval-Print Loop
type REPL struct {
	registry *commands.Registry
	context  *commands.Context
	reader   *bufio.Scanner
}

// New creates a new REPL instance
func New(registry *commands.Registry, context *commands.Context) *REPL {
	return &REPL{
		registry: registry,
		context:  context,
		reader:   bufio.NewScanner(os.Stdin),
	}
}

// Start begins the REPL loop
func (r *REPL) Start() {
	for {
		fmt.Print("Pokedex > ")
		if !r.reader.Scan() {
			break
		}

		input := r.reader.Text()
		if err := r.processInput(input); err != nil {
			fmt.Println(err)
		}
	}
}

// processInput handles a single line of user input
func (r *REPL) processInput(input string) error {
	parts := cleanInput(input)
	if len(parts) == 0 {
		return nil
	}

	cmdName := parts[0]
	args := parts[1:]

	cmd, exists := r.registry.Get(cmdName)
	if !exists {
		return fmt.Errorf("unknown command")
	}

	return cmd.Execute(r.context, args)
}

// cleanInput converts input to lowercase and splits into words
func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}
