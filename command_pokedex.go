package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config) error {
	pokedex := cfg.pokeapiClient.PokedexGetAll()
	if len(pokedex) < 1 {
		return errors.New("Your Pokedex is empty")
	}
	fmt.Println("Your Pokedex:")
	for _, value := range pokedex {
		fmt.Printf(" - %s\n", value.Name)
	}

	return nil
}