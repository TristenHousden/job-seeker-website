package geocoding

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{Timeout: 15 * time.Second},
	}
}

type geocodeResponse struct {
	Features []struct {
		Properties struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"properties"`
	} `json:"features"`
}

func (c *Client) Geocode(ctx context.Context, locationName string) (lat, lng float64, err error) {
	if c.apiKey == "" {
		return 0, 0, fmt.Errorf("GEOAPIFY_API_KEY not set")
	}
	u, err := url.Parse("https://api.geoapify.com/v1/geocode/search")
	if err != nil {
		return 0, 0, err
	}
	q := u.Query()
	q.Set("text", locationName)
	q.Set("apiKey", c.apiKey)
	q.Set("filter", "countrycode:au")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("geoapify status %d", resp.StatusCode)
	}

	var body geocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, 0, err
	}
	if len(body.Features) == 0 {
		return 0, 0, fmt.Errorf("no geocode results for %q", locationName)
	}
	p := body.Features[0].Properties
	return p.Lat, p.Lon, nil
}
