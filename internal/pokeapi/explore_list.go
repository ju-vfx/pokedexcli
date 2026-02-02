package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListExplore -
func (c *Client) ListExplore(areaId string) (RespExploreLocation, error) {
	url := baseURL + "/location-area/" + areaId

	if val, ok := c.cache.Get(url); ok {
		exploreResp := RespExploreLocation{}
		err := json.Unmarshal(val, &exploreResp)
		if err != nil {
			return RespExploreLocation{}, err
		}

		return exploreResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespExploreLocation{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespExploreLocation{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespExploreLocation{}, err
	}

	exploreResp := RespExploreLocation{}
	err = json.Unmarshal(dat, &exploreResp)
	if err != nil {
		return RespExploreLocation{}, err
	}

	c.cache.Add(url, dat)
	return exploreResp, nil
}
