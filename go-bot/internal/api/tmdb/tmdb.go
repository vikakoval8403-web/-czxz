package tmdb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Movie struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	ReleaseDate string  `json:"release_date"`
	VoteAverage float64 `json:"vote_average"`
	PosterPath  string  `json:"poster_path"`
	Overview    string  `json:"overview"`
}

type TMDBClient struct {
	APIKey       string
	BaseURL      string
	ImageBaseURL string
}

func NewTMDBClient(apiKey, baseURL, imageBaseURL string) *TMDBClient {
	return &TMDBClient{APIKey: apiKey, BaseURL: baseURL, ImageBaseURL: imageBaseURL}
}

func (c *TMDBClient) SearchMovie(query string) (*Movie, error) {
	searchURL := fmt.Sprintf("%s/search/movie?api_key=%s&query=%s&language=uk-UA",
		c.BaseURL, c.APIKey, url.QueryEscape(query))

	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("помилка API: статус %d", resp.StatusCode)
	}

	var result struct {
		Results []Movie `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Results) == 0 {
		return nil, nil
	}
	return &result.Results[0], nil
}

func (c *TMDBClient) GetTrendingMovies() ([]Movie, error) {
	trendingURL := fmt.Sprintf("%s/trending/movie/day?api_key=%s&language=uk-UA",
		c.BaseURL, c.APIKey)

	resp, err := http.Get(trendingURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Results []Movie `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Results, nil
}
