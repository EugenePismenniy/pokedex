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

type AreaPokemonEncounters struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	BaseExperience         int    `json:"base_experience"`
	Height                 int    `json:"height"`
	ID                     int    `json:"id"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Name                   string `json:"name"`
	Stats                  []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Weight int `json:"weight"`
}

func NewPokeApiClient() PokeApiClient {
	return PokeApiClient{
		cache: pokecache.NewCache(time.Second * 120),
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

func (client PokeApiClient) GetAreaPokemonEncounters(areaName string) (AreaPokemonEncounters, error) {

	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", areaName)

	areaPokemonEncounters := AreaPokemonEncounters{}

	cachedData, ok := client.cache.Get(url)

	if !ok {

		res, err := http.Get(url)
		if err != nil {
			return areaPokemonEncounters, fmt.Errorf("Fail get area pokemons '%s': %v", url, err)
		}

		defer res.Body.Close()

		if res.StatusCode > 299 {
			return areaPokemonEncounters, fmt.Errorf("Fail get area pokemons '%s': bad status code %d", url, res.StatusCode)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return areaPokemonEncounters, err
		}

		cachedData = data

		client.cache.Add(url, data)
	}

	if err := json.Unmarshal(cachedData, &areaPokemonEncounters); err != nil {
		return areaPokemonEncounters, err
	}

	return areaPokemonEncounters, nil
}

func (client PokeApiClient) GetPokemon(pokemonName string) (Pokemon, error) {

	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", pokemonName)

	pokemon := Pokemon{}

	cachedData, ok := client.cache.Get(url)

	if !ok {

		res, err := http.Get(url)
		if err != nil {
			return pokemon, fmt.Errorf("Fail get pokemon '%s': %v", url, err)
		}

		defer res.Body.Close()

		if res.StatusCode > 299 {
			return pokemon, fmt.Errorf("Fail get pokemon '%s': bad status code %d", url, res.StatusCode)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return pokemon, err
		}

		cachedData = data

		client.cache.Add(url, data)
	}

	if err := json.Unmarshal(cachedData, &pokemon); err != nil {
		return pokemon, err
	}

	return pokemon, nil
}
