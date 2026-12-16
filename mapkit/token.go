package mapkit

import (
	"errors"
	"regexp"

	"github.com/krishnassh/darwin-maps-server/config"
)

var dataTokenRe = regexp.MustCompile(`data-token="([^"]+)"`)

// FetchToken returns the MapKit JWT embedded in the Apple Maps page.
func (c *Client) FetchToken() (string, error) {
	body, err := c.get(config.MapsURL, "")
	if err != nil {
		return "", err
	}

	match := dataTokenRe.FindSubmatch(body)
	if match == nil {
		return "", errors.New("data-token not found in page")
	}

	return string(match[1]), nil
}
