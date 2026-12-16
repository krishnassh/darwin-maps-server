package mapkit

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/krishnassh/darwin-maps-server/config"
	"github.com/krishnassh/darwin-maps-server/models"
)

// Bootstrap exchanges a MapKit JWT for an access key and access token.
func (c *Client) Bootstrap(token string) (models.BootstrapResponse, error) {
	var data models.BootstrapResponse

	body, err := c.get(config.BootstrapURL, token)
	if err != nil {
		return data, err
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return data, fmt.Errorf("decode bootstrap response: %w", err)
	}

	if data.AccessKey == "" || data.AuthInfo.AccessToken == "" {
		return data, errors.New("bootstrap response is missing accessKey or access_token")
	}

	return data, nil
}
