package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config) error {
	pokemonId := cfg.commandArgs[0]
	if pokemonId == "" {
		return errors.New("No Pokemon given")
	}
	pokemonResp, ok := cfg.pokeapiClient.PokedexGet(pokemonId)
	if !ok {
		return errors.New("You have not caught that pokemon")
	}

	fmt.Printf("Name: %s\n", pokemonResp.Name)
	fmt.Printf("Height: %d\n", pokemonResp.Height)
	fmt.Printf("Weight: %d\n", pokemonResp.Weight)
	fmt.Println("Stats:")
	for _, s := range pokemonResp.Stats {
		name := s.Stat.Name
		value := s.BaseStat
		fmt.Printf("  -%s: %d\n", name, value)
	}
	fmt.Println("Types:")
	for _, t := range pokemonResp.Types {
		name := t.Type.Name
		fmt.Printf("  - %s\n", name)
	}

	return nil
}