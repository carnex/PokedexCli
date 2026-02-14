package main

import (
	"time"

	"github.com/carnex/pokedex/internal/pokeapi"
	"github.com/carnex/pokedex/internal/pokecache"
)

func main() {
	cache := pokecache.NewCache(5 * time.Minute)
	client := pokeapi.NewClient(cache)
	startRepl(client)
}
