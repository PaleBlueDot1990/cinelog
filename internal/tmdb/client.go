package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const baseURL = "https://api.themoviedb.org/3"
const imageBaseURL = "https://image.tmdb.org/t/p"

// Client is the TMDB API client.
type Client struct {
	httpClient *http.Client
	token      string
}

// NewClient creates a new TMDB API client with the given read access token.
func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		token:      token,
	}
}

// doRequest performs an authenticated GET request to the TMDB API.
func (c *Client) doRequest(ctx context.Context, path string, params url.Values) ([]byte, error) {
	reqURL := fmt.Sprintf("%s%s", baseURL, path)
	if params != nil {
		reqURL += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDB API error (status %d): %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// SearchMovies searches for movies by query string.
func (c *Client) SearchMovies(ctx context.Context, query string, page int) (*SearchResult, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("page", strconv.Itoa(page))
	params.Set("include_adult", "false")

	body, err := c.doRequest(ctx, "/search/movie", params)
	if err != nil {
		return nil, err
	}

	var result SearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing search results: %w", err)
	}

	return &result, nil
}

// GetMovie fetches detailed information about a movie by its TMDB ID.
// Uses append_to_response to include credits in a single request.
func (c *Client) GetMovie(ctx context.Context, movieID int) (*MovieDetail, error) {
	params := url.Values{}
	params.Set("append_to_response", "credits")

	path := fmt.Sprintf("/movie/%d", movieID)
	body, err := c.doRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}

	var movie MovieDetail
	if err := json.Unmarshal(body, &movie); err != nil {
		return nil, fmt.Errorf("parsing movie details: %w", err)
	}

	return &movie, nil
}

// GetTrending fetches trending movies for a given time window ("day" or "week").
func (c *Client) GetTrending(ctx context.Context, timeWindow string, page int) (*SearchResult, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))

	path := fmt.Sprintf("/trending/movie/%s", timeWindow)
	body, err := c.doRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}

	var result SearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing trending results: %w", err)
	}

	return &result, nil
}

// GetGenres fetches the list of official movie genres.
func (c *Client) GetGenres(ctx context.Context) ([]Genre, error) {
	body, err := c.doRequest(ctx, "/genre/movie/list", nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Genres []Genre `json:"genres"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing genres: %w", err)
	}

	return result.Genres, nil
}

// PosterURL constructs a full poster image URL from a TMDB poster path.
// size can be: w92, w154, w185, w342, w500, w780, original
func PosterURL(posterPath string, size string) string {
	if posterPath == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s%s", imageBaseURL, size, posterPath)
}

// BackdropURL constructs a full backdrop image URL from a TMDB backdrop path.
// size can be: w300, w780, w1280, original
func BackdropURL(backdropPath string, size string) string {
	if backdropPath == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s%s", imageBaseURL, size, backdropPath)
}
