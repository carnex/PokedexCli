package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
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

func PullLocationData(baseApi string) (PokeLocation, error) {
	var output PokeLocation
	fullUrl := baseApi + "location-area"
	res, err := http.Get(fullUrl)
	if err != nil {
		return output, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return output, err
	}
	json.Unmarshal(data, &output)
	return output, nil

}
