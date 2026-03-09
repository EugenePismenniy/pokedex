package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"

	"github.com/EugenePismenniy/pokedexcli/internal/pokeapi"
)

type commandConfig struct {
	nextLocationAreasURL     *string
	previousLocationAreasURL *string
	pokeApiClient            pokeapi.PokeApiClient
	pokemons                 map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *commandConfig, commandArgs []string) error
}

func main() {

	commandMap := getCommands()

	config := commandConfig{
		nextLocationAreasURL:     nil,
		previousLocationAreasURL: nil,
		pokeApiClient:            pokeapi.NewPokeApiClient(),
		pokemons:                 map[string]pokeapi.Pokemon{},
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {

		fmt.Print("Pokedex > ")

		scanner.Scan()

		clArgs := cleanInput(scanner.Text())
		if len(clArgs) == 0 {
			fmt.Println("Unknown command")
			continue
		}

		if command, exists := commandMap[clArgs[0]]; exists {

			if err := command.callback(&config, clArgs[1:]); err != nil {
				fmt.Printf("Error: %v\n", err)
			}

		} else {
			fmt.Println("Unknown command")
		}
	}
}

func commandPokedex(config *commandConfig, commandArgs []string) error {

	fmt.Println("Your Pokedex:")

	for pokemonName, _ := range config.pokemons {
		fmt.Printf(" - %s\n", pokemonName)
	}

	return nil
}

func commandInspect(config *commandConfig, commandArgs []string) error {

	if len(commandArgs) == 0 {
		return fmt.Errorf("The pokemon name is requered")
	}

	pokemonName := commandArgs[0]

	pokemon, exists := config.pokemons[pokemonName]

	if !exists {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, st := range pokemon.Stats {
		fmt.Printf(" -%s: %d\n", st.Stat.Name, st.BaseStat)
	}

	fmt.Println("Types:")
	for _, tp := range pokemon.Types {
		fmt.Printf(" - %s\n", tp.Type.Name)
	}

	return nil
}

func commandCatch(config *commandConfig, commandArgs []string) error {

	if len(commandArgs) == 0 {
		return fmt.Errorf("The pokemon name is requered")
	}

	pokemonName := commandArgs[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	if _, exists := config.pokemons[pokemonName]; exists {
		fmt.Printf("%s was caught!\n", pokemonName)
		return nil
	}

	pokemon, err := config.pokeApiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	res := rand.Intn(int(float32(pokemon.BaseExperience) * float32(1.5)))
	if res > pokemon.BaseExperience {
		fmt.Printf("%s was caught!\nYou may now inspect it with the inspect command.\n", pokemonName)
		config.pokemons[pokemonName] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandExplore(config *commandConfig, commandArgs []string) error {

	if len(commandArgs) == 0 {
		return fmt.Errorf("The area name is requered")
	}

	areaName := commandArgs[0]

	fmt.Printf("Exploring %s...\n", areaName)

	areaPokemonEncounters, err := config.pokeApiClient.GetAreaPokemonEncounters(areaName)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, pokemonEncounter := range areaPokemonEncounters.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemonEncounter.Pokemon.Name)
	}

	return nil
}

func commandMap(config *commandConfig, commandArgs []string) error {

	locationAreas, err := config.pokeApiClient.GetPokeLocationAreas(config.nextLocationAreasURL)
	if err != nil {
		return err
	}

	config.previousLocationAreasURL = locationAreas.Previous
	config.nextLocationAreasURL = locationAreas.Next

	for _, res := range locationAreas.Results {
		fmt.Println(res.Name)
	}

	return nil
}

func commandMapb(config *commandConfig, commandArgs []string) error {
	locationAreas, err := config.pokeApiClient.GetPokeLocationAreas(config.previousLocationAreasURL)
	if err != nil {
		return err
	}

	config.previousLocationAreasURL = locationAreas.Previous
	config.nextLocationAreasURL = locationAreas.Next

	for _, res := range locationAreas.Results {
		fmt.Println(res.Name)
	}

	return nil
}

func commandExit(config *commandConfig, commandArgs []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *commandConfig, commandArgs []string) error {

	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for k, v := range getCommands() {
		fmt.Printf("%s: %s\n", k, v.description)
	}

	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displaying the next names of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displaying the previous names of 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <area_name>",
			description: "Displaying all pokemon on area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Catching Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Printing Pokemon info",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Printing a list of all the names of the Pokemon the user has caught",
			callback:    commandPokedex,
		},
	}
}
