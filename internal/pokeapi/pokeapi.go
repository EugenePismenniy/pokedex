package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/EugenePismenniy/pokedexcli/internal/pokecache"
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

type PokeApiClient struct {
	cache pokecache.Cache
}

func NewPokeApiClient() PokeApiClient {
	return PokeApiClient{
		cache: pokecache.NewCache(time.Second * 30),
	}
}

func (client PokeApiClient) GetPokeLocationAreas(_url *string) (PokeLocationAreas, error) {

	var url string

	if _url == nil {
		url = "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	} else {
		url = *_url
	}

	locationAreas := PokeLocationAreas{}

	cachedData, ok := client.cache.Get(url)

	if !ok {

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

		cachedData = data

		client.cache.Add(url, data)
	}

	if err := json.Unmarshal(cachedData, &locationAreas); err != nil {
		return locationAreas, err
	}

	return locationAreas, nil
}
