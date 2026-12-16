// Package mapkit fetches the MapKit token and keys from Apple Maps.
package mapkit

import (
	"fmt"
	"io"
	"net/http"

	"github.com/krishnassh/darwin-maps-server/config"
)

// Client talks to the Apple Maps endpoints.
type Client struct {
	http *http.Client
}

// NewClient returns a Client with a request timeout.
func NewClient() *Client {
	// A map asks for many tiles at once, and the imagery host speaks only HTTP/1.1, so keep
	// those connections open. The default of two has most tiles waiting on a new handshake.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = 32
	return &Client{http: &http.Client{Timeout: config.Timeout, Transport: transport}}
}

// get requests url with browser-like headers and returns the body of a 200 response,
// or nothing for a 204.
// A non-empty token is sent as a bearer token.
func (c *Client) get(url, token string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", config.AcceptLanguage)
	req.Header.Set("User-Agent", config.UserAgent)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Origin", config.Origin)
		req.Header.Set("Referer", config.Referer)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}

	return io.ReadAll(resp.Body)
}
