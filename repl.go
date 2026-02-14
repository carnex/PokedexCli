package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/carnex/pokedex/internal/pokeapi"
)

func startRepl(client *pokeapi.Client) {
	reader := bufio.NewScanner(os.Stdin)
	cfg := config{
		client: *client,
	}

	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(&cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config) error
}

type config struct {
	next     string
	previous string
	client   pokeapi.Client
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays 20 pokemon locations subsequent querys will show next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 pokemon locations",
			callback:    commandMapb,
		},
	}
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func commandMap(cfg *config) error {
	url := pokeapi.BaseApi
	if cfg.next != "" {
		url = cfg.next
	}
	locations, err := cfg.client.PullLocationData(url)
	if err != nil {
		return err
	}
	if locations.Previous != nil {
		cfg.previous = *locations.Previous
	} else {
		cfg.previous = ""
	}
	cfg.next = locations.Next

	for _, local := range locations.Results {
		fmt.Println(local.Name)
	}
	return nil
}

func commandMapb(cfg *config) error {
	if cfg.previous == "" {
		return fmt.Errorf("No previous locations available")
	}
	locations, err := cfg.client.PullLocationData(cfg.previous)
	if err != nil {
		return err
	}
	if locations.Previous != nil {
		cfg.previous = *locations.Previous
	} else {
		cfg.previous = ""
	}
	cfg.next = locations.Next
	for _, local := range locations.Results {
		fmt.Println(local.Name)
	}
	return nil
}
