package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type PokeLocationAreas struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetPokeLocationAreas(_url *string) (PokeLocationAreas, error) {

	var url string

	if _url == nil {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = *_url
	}

	locationAreas := PokeLocationAreas{}

	res, err := http.Get(url)
	if err != nil {
		return locationAreas, fmt.Errorf("Fail get Poke location areas '%s': %v", url, err)
	}

	defer res.Body.Close()

	if res.StatusCode > 299 {
		return locationAreas, fmt.Errorf("Fail get Poke location areas '%s': bad status code %d", url, res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return locationAreas, err
	}

	if err := json.Unmarshal(data, &locationAreas); err != nil {
		return locationAreas, err
	}

	return locationAreas, nil
}
