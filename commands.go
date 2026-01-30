package main

import (
	"fmt"
	"os"
	"net/http"
	"encoding/json"
	"io"
)

type cliCommand struct {
	name		string
	description string
	callback	func(*config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Display the next locations of the Pokemon world",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Display the previous locations of the Pokemon world",
			callback: commandMapb,
		},
	}
}

func commandExit(conf *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(conf *config) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n")
	for _, c := range getCommands() {
		fmt.Printf("\n%s: %s", c.name, c.description)
	}
	fmt.Print("\n")
	return nil
}

type locationArea struct {
	Count		int		`json:"count"`
	Next		string 	`json:"next"`
	Previous 	*string `json:"previous`
	Results 	[]struct {
		Name	string	`json:"name"`
		URL		string	`json:"url`
	}	`json:"results"`
}

func commandMap(conf *config) error {
	if conf.Next == "" {
		conf.Next = "https://pokeapi.co/api/v2/location-area"
	}
	baseURL := conf.Next
	res, err := http.Get(baseURL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Non-OK status code: %d", res.StatusCode)
	}

	locArea := locationArea{}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, &locArea); err != nil {
		return err
	}

	conf.Next = locArea.Next
	if locArea.Previous != nil {
		conf.Previous = *locArea.Previous
	}
	
	for i := range locArea.Results {
		fmt.Println(locArea.Results[i].Name)
	}

	return nil
}

func commandMapb(conf *config) error {
	if conf.Previous == "" {
		return fmt.Errorf("No previous locations")
	}
	baseURL := conf.Previous
	res, err := http.Get(baseURL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Non-OK status code: %d", res.StatusCode)
	}

	locArea := locationArea{}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, &locArea); err != nil {
		return err
	}

	conf.Next = locArea.Next
	if locArea.Previous != nil {
		conf.Previous = *locArea.Previous
	}
	
	for i := range locArea.Results {
		fmt.Println(locArea.Results[i].Name)
	}

	return nil
}