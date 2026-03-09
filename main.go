package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/EugenePismenniy/pokedexcli/internal/pokeapi"
)

type commandConfig struct {
	nextLocationAreasURL     *string
	previousLocationAreasURL *string
	pokeApiClient            pokeapi.PokeApiClient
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
	}
}
