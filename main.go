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
	callback    func(config *commandConfig) error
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

		scanner.Text()

		cmd := string(scanner.Text())

		command, exists := commandMap[cmd]
		if exists {
			command.callback(&config)
		} else {
			fmt.Println("Unknown command")
		}

	}

}

func commandMap(config *commandConfig) error {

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

func commandMapb(config *commandConfig) error {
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

func commandExit(config *commandConfig) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *commandConfig) error {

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
	}
}
