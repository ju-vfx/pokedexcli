package pokeapi

func (c *Client) PokedexAdd(pokemon Pokemon) {
	c.pokedex[pokemon.Name] = pokemon
}

func (c *Client) PokedexGet(pokemonId string) (Pokemon, bool) {
	if pokemon, ok := c.pokedex[pokemonId]; ok {
		return pokemon, true
	}
	return Pokemon{}, false
}

func (c *Client) PokedexGetAll() (map[string]Pokemon) {
	return c.pokedex
}