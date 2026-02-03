package pokeapi

import (
	"net/http"
	"time"

	"github.com/ju-vfx/pokedexcli/internal/pokecache"
)

// Client -
type Client struct {
	cache      pokecache.Cache
	httpClient http.Client
	pokedex	   map[string]Pokemon 
}

// NewClient -
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
		pokedex: make(map[string]Pokemon),
	}
}
