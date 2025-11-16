# Pokedex CLI

A command-line Pokedex application written in Go that allows you to explore Pokemon locations, catch Pokemon, and manage your personal collection using the [PokeAPI](https://pokeapi.co).

## Features

- Interactive REPL (Read-Eval-Print Loop) interface
- Explore Pokemon location areas from the PokeAPI
- Catch Pokemon with probability-based mechanics
- Manage your personal Pokedex collection
- Inspect caught Pokemon details
- Built-in HTTP response caching for improved performance
- Thread-safe concurrent operations

## Installation

### Prerequisites

- Go 1.16 or higher

### Build

```bash
go build -o pokedexcli
```

## Usage

Start the interactive Pokedex REPL:

```bash
./pokedexcli
```

You'll be greeted with a prompt where you can enter commands:

```
Pokedex >
```

## Available Commands

| Command | Arguments | Description |
|---------|-----------|-------------|
| `help` | - | Display available commands |
| `exit` | - | Exit the Pokedex |
| `map` | - | Display next 20 location areas |
| `mapb` | - | Display previous 20 location areas |
| `explore` | `<area-name>` | List Pokemon found in a specific location area |
| `catch` | `<pokemon-name>` | Attempt to catch a Pokemon |
| `inspect` | `<pokemon-name>` | View details of a caught Pokemon |
| `pokedex` | - | List all caught Pokemon |

## Example Session

```bash
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore eterna-city-area
Found Pokemon in eterna-city-area:
 - budew
 - buneary
 - wurmple

Pokedex > catch budew
Throwing a Pokeball at budew...
budew was caught!

Pokedex > inspect budew
Name: budew
Height: 2
Weight: 12
Stats:
  - hp: 40
  - attack: 30
  - defense: 35
Types:
  - grass
  - poison

Pokedex > pokedex
Your Pokedex:
  - budew

Pokedex > exit
Closing the Pokedex... Goodbye!
```

## Architecture

The application follows clean architecture principles with clear separation of concerns:

- **API Client Layer** (`internal/pokeapi`): Handles HTTP communication with PokeAPI
- **Domain Layer** (`internal/domain`): Business logic for Pokemon and Pokedex management
- **Command Layer** (`internal/commands`): Command pattern implementation for each user action
- **REPL Layer** (`internal/repl`): Interactive loop and input processing
- **Caching Layer** (`internal/pokecache`): Thread-safe TTL-based HTTP response cache

For detailed architecture documentation, see [CLAUDE.md](CLAUDE.md).

## Catch Mechanics

Pokemon catching uses probability-based logic:
- Catch probability is inversely related to the Pokemon's base experience
- Higher base experience = harder to catch
- Each catch attempt is a random roll against the calculated catch chance
- Catch rates are clamped between 10% and 90%

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test -v ./...
```

Test a specific package:

```bash
go test ./internal/pokecache
go test ./internal/repl
```

## Technologies

- **Language**: Go
- **API**: [PokeAPI v2](https://pokeapi.co/api/v2)
- **Concurrency**: Goroutines and sync primitives (RWMutex)
- **Testing**: Go's built-in testing framework

## Project Structure

```
pokedexcli/
├── main.go                         # Entry point
├── internal/
│   ├── pokecache/                  # Caching layer
│   ├── pokeapi/                    # API client
│   ├── domain/                     # Business logic
│   ├── commands/                   # Command implementations
│   └── repl/                       # REPL logic
├── CLAUDE.md                       # Detailed architecture documentation
└── README.md                       # This file
```

## License

This project was created as part of the [Boot.dev](https://boot.dev) curriculum.
