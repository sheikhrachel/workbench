package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGetWeather(t *testing.T) {
	const key = "example+key&value"
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Query().Get("key") != key || r.URL.Query().Get("q") != "Seattle" {
			t.Error("expected an HTTPS request with the API key and Seattle query")
		}
		if _, ok := r.Context().Deadline(); !ok {
			t.Error("missing request deadline")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"current":{"temp_f":55.4}}`)),
		}, nil
	})}
	temp, err := getWeather(t.Context(), client, key)
	if err != nil || temp != 55.4 {
		t.Errorf("getWeather = %v, %v", temp, err)
	}
}

func TestGetWeatherHidesKeyOnFailure(t *testing.T) {
	const key = "test-secret"
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("offline")
	})}
	_, err := getWeather(t.Context(), client, key)
	if err == nil || strings.Contains(err.Error(), key) {
		t.Fatal("expected a request error without the API key")
	}
}
