package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config) error {
	areaId := cfg.commandArgs[0]
	if areaId == "" {
		return errors.New("No area to explore")
	}
	exploreResp, err := cfg.pokeapiClient.ListExplore(areaId)
	if err != nil {
		return err
	}

	fmt.Printf("\nExploring %s...\n", areaId)
	fmt.Println("Found Pokemon:")
	for _, enc := range exploreResp.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}
