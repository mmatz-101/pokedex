// Package pokeapi provides a client for interacting with the PokeAPI.
// It handles HTTP communication, response parsing, and integrates with the caching layer.
package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/mmatz-101/pokedexcli/internal/pokecache"
)

// Client handles communication with the PokeAPI
type Client struct {
	baseURL    string
	cache      *pokecache.Cache
	httpClient *http.Client
}

// NewClient creates a new PokeAPI client
func NewClient(baseURL string, cache *pokecache.Cache) *Client {
	return &Client{
		baseURL:    baseURL,
		cache:      cache,
		httpClient: &http.Client{},
	}
}

// fetchWithCache performs an HTTP GET request with caching
func (c *Client) fetchWithCache(url string) ([]byte, error) {
	// Check cache first
	if data, found := c.cache.Get(url); found {
		return data, nil
	}

	// Cache miss - make actual HTTP request
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Store in cache
	c.cache.Add(url, data)
	return data, nil
}

// GetLocationAreas fetches a paginated list of location areas
func (c *Client) GetLocationAreas(url string) (*LocationAreasResponse, error) {
	if url == "" {
		url = c.baseURL + "/location-area"
	}

	data, err := c.fetchWithCache(url)
	if err != nil {
		return nil, err
	}

	var result LocationAreasResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetLocationArea fetches details about a specific location area
func (c *Client) GetLocationArea(name string) (*LocationAreaDetail, error) {
	url := c.baseURL + "/location-area/" + name

	data, err := c.fetchWithCache(url)
	if err != nil {
		return nil, err
	}

	var result LocationAreaDetail
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetPokemon fetches details about a specific Pokemon
func (c *Client) GetPokemon(name string) (*PokemonDetail, error) {
	url := c.baseURL + "/pokemon/" + name

	data, err := c.fetchWithCache(url)
	if err != nil {
		return nil, err
	}

	var result PokemonDetail
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
