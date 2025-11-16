# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Pokedex CLI application written in Go that interacts with the PokeAPI (https://pokeapi.co/api/v2). It's an interactive REPL that allows users to explore Pokemon locations, catch Pokemon, and manage their own Pokedex collection.

## Common Commands

### Build and Run
```bash
go build -o pokedexcli
./pokedexcli
```

### Testing
```bash
# Run all tests
go test ./...

# Test specific package
go test ./internal/pokecache
go test ./internal/repl

# Test with verbose output
go test -v ./...
```

## Architecture

The application follows a clean architecture with clear separation of concerns:

### Package Structure

```
pokedexcli/
├── main.go                         # Entry point - wires dependencies
├── internal/
│   ├── pokecache/                  # Caching layer
│   │   ├── pokecache.go           # Thread-safe cache with TTL
│   │   └── pokecache_test.go      # Cache tests
│   ├── pokeapi/                    # API client layer
│   │   ├── client.go              # HTTP client with caching
│   │   └── types.go               # API response structs
│   ├── domain/                     # Business logic
│   │   ├── pokemon.go             # Pokemon model & catch logic
│   │   └── pokedex.go             # Pokedex collection management
│   ├── commands/                   # Command implementations
│   │   ├── command.go             # Command interface & registry
│   │   ├── help.go                # help/exit commands
│   │   ├── map.go                 # map/mapb commands
│   │   ├── explore.go             # explore command
│   │   ├── catch.go               # catch command
│   │   └── inspect.go             # inspect/pokedex commands
│   └── repl/                       # REPL logic
│       ├── repl.go                # REPL loop & input processing
│       └── repl_test.go           # Input processing tests
```

### Layered Architecture

**1. API Client Layer (internal/pokeapi)**
- `Client` struct handles all HTTP communication with PokeAPI
- Integrates with caching layer transparently
- Methods: `GetLocationAreas()`, `GetLocationArea()`, `GetPokemon()`
- API response types are isolated in `types.go`

**2. Domain Layer (internal/domain)**
- `Pokemon` struct represents the domain model (not tied to API structure)
- `Pokedex` provides thread-safe collection management with `sync.RWMutex`
- Business logic lives here:
  - Catch probability calculation: `CalculateCatchChance()`
  - Catch attempt logic: `AttemptCatch()`
  - Conversion from API responses: `NewPokemonFromAPI()`

**3. Command Layer (internal/commands)**
- Command pattern with `Command` interface
- Each command is self-contained in its own file
- `Context` struct provides access to:
  - `APIClient`: for fetching data
  - `Pokedex`: for managing caught Pokemon
  - `PagingState`: for map navigation state
- `Registry` manages command registration and lookup

**4. REPL Layer (internal/repl)**
- `REPL` struct manages the interactive loop
- Input processing: `cleanInput()` normalizes user input
- Command dispatch to registry
- Error handling and display

**5. Caching Layer (internal/pokecache)**
- Thread-safe cache with `sync.RWMutex`
- Automatic expiration via background goroutine
- Used by API client to cache all HTTP responses

### Data Flow

1. User input → REPL → `cleanInput()` → command name + args
2. Registry lookup → Command.Execute() with Context
3. Command uses APIClient → checks cache → HTTP request if needed
4. API response → converted to domain model
5. Domain logic executed (e.g., catch attempt)
6. Result stored in Pokedex or displayed to user

### Dependency Injection

`main.go` is minimal (~30 lines) and only responsible for:
1. Creating dependencies (cache, API client, pokedex)
2. Wiring them together via Context
3. Starting the REPL

This makes the application highly testable - each layer can be tested independently by mocking its dependencies.

### Catch Mechanics

Pokemon catching uses probability-based logic in `domain/pokemon.go`:
- `CalculateCatchChance()` determines success rate from base experience
- Higher base experience = harder to catch (inverse relationship)
- Random roll (0-99) compared against calculated catch chance
- Catch rates clamped between 10%-90%

### Thread Safety

Two areas use mutexes for concurrency safety:
- `pokecache.Cache`: RWMutex for concurrent cache access
- `domain.Pokedex`: RWMutex for concurrent Pokedex access
