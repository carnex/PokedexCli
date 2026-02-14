package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/carnex/pokedex/internal/pokecache"
)

const BaseApi = "https://pokeapi.co/api/v2/"

type PokeLocation struct {
	Next     string   `json:"next"`
	Previous *string  `json:"previous"`
	Results  []Result `json:"results"`
}

type Result struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Client struct {
	cache      *pokecache.Cache
	httpClient *http.Client
}

func NewClient(cache *pokecache.Cache) *Client {
	return &Client{
		cache:      cache,
		httpClient: &http.Client{},
	}
}

func (c *Client) PullLocationData(baseApi string) (PokeLocation, error) {
	var output PokeLocation
	fullUrl := baseApi + "location-area"
	data, found := c.cache.Get(fullUrl)
	if found {
		json.Unmarshal(data, &output)
		return output, nil
	} else {
		res, err := http.Get(fullUrl)
		if err != nil {
			return output, err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			return output, err
		}
		c.cache.Add(fullUrl, data)
		json.Unmarshal(data, &output)
		return output, nil
	}
}
