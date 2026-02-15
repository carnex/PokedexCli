package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/carnex/pokedex/internal/pokeapi"
)

func startRepl(client *pokeapi.Client) {
	reader := bufio.NewScanner(os.Stdin)
	cfg := config{
		client: *client,
		pokedex: Pokedex{
			make(map[string]pokeapi.Pokemon),
		},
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
			err := command.callback(&cfg, words)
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
	callback    func(cfg *config, args []string) error
}

type config struct {
	next     string
	previous string
	client   pokeapi.Client
	pokedex  Pokedex
}

type Pokedex struct {
	Captured map[string]pokeapi.Pokemon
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
		"explore": {
			name:        "explore",
			description: "See a list of all pokemon available in location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to capture a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect Pokemon that you have caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "view captured pokemon",
			callback:    commandPokedex,
		},
	}
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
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

func commandMap(cfg *config, args []string) error {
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

func commandMapb(cfg *config, args []string) error {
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

func commandExplore(cfg *config, args []string) error {
	if len(args) == 1 {
		return fmt.Errorf("must provide location name")
	}
	locations, err := cfg.client.PullLocationDeatils(args[1])
	if err != nil {
		return err
	}
	for _, val := range locations.PokemonEncounters {
		fmt.Println(val.Pokemon.Name)
		fmt.Println(val.Pokemon.URL)
	}
	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 1 {
		return fmt.Errorf("Must provide name of pokemon")
	}
	pokemon, err := cfg.client.PullPokemonDetails(args[1])
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	captureAttempt := rand.Intn(pokemon.BaseExperience)
	if captureAttempt <= 45 {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.pokedex.Captured[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}

func commandInspect(cfg *config, args []string) error {
	if len(args) == 1 {
		return fmt.Errorf("Must provide name of pokemon")
	}
	pokemon, ok := cfg.pokedex.Captured[args[1]]
	if ok {
		fmt.Println("Name:", pokemon.Name)
		fmt.Println("Height:", pokemon.Height)
		fmt.Println("Weight:", pokemon.Weight)
		fmt.Println("Stats:")
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, typeInfo := range pokemon.Types {
			fmt.Println("  -", typeInfo.Type.Name)
		}
	} else {
		fmt.Printf("Pokemon has yet to be captured")
	}

	return nil
}

func commandPokedex(cfg *config, args []string) error {
	for _, val := range cfg.pokedex.Captured {
		fmt.Println(" -", val.Name)
	}
	return nil
}
