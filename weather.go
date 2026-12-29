package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
)

func getWeather(ctx context.Context, client *http.Client, key string) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	const endpoint = "https://api.weatherapi.com/v1/current.json"
	query := url.Values{"key": {key}, "q": {"Seattle"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		// The URL in the client error includes the API key.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return 0, urlErr.Err
		}
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, errors.New(resp.Status)
	}
	var weather struct {
		Current struct {
			TempF float64 `json:"temp_f"`
		} `json:"current"`
	}
	err = json.NewDecoder(resp.Body).Decode(&weather)
	return weather.Current.TempF, err
}
