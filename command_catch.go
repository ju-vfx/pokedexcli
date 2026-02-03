package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config) error {
	pokemonId := cfg.commandArgs[0]
	if pokemonId == "" {
		return errors.New("No Pokemon given")
	}
	pokemonResp, err := cfg.pokeapiClient.Catch(pokemonId)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonResp.Name)
	r := rand.Float64()
	catchChance := 1.0 - (float64(pokemonResp.BaseExperience) / 300.0)
	if r <= catchChance {
		fmt.Printf("%s was caught!\n", pokemonResp.Name)
		cfg.pokeapiClient.PokedexAdd(pokemonResp)
	} else {
		fmt.Printf("%s escaped!\n", pokemonResp.Name)
	}

	return nil
}