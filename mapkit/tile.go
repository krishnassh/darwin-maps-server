package mapkit

import (
	"net/url"
	"strconv"

	"github.com/krishnassh/darwin-maps-server/config"
)

// Image fetches a PNG, at twice its size in points, from the "icon" or "shield" service.
// No image is nil.
func (c *Client) Image(accessKey, tint, service string, query url.Values) ([]byte, error) {
	for name, value := range map[string]string{
		"scale": "2", "style": "1", "v": config.TileVersion, "lang": "en", "country": "IN",
		"tint": tint, "emphasis": "standard", "accessKey": accessKey,
	} {
		query.Set(name, value)
	}
	return c.get(config.ImageURL+"/"+service+"?"+query.Encode(), "")
}

// Tile fetches a tile with an access key from Bootstrap. The tint is "light" or "dark".
// The kinds used here are
// "standard" (the base map), "road" and "poi". A tile with nothing in it can be empty.
func (c *Client) Tile(accessKey, tint, kind string, z, x, y int) ([]byte, error) {
	q := url.Values{
		"x": {strconv.Itoa(x)}, "y": {strconv.Itoa(y)}, "z": {strconv.Itoa(z)},
		"scale": {"1"}, "style": {"1"}, "v": {config.TileVersion}, "type": {kind},
		"lang": {"en"}, "country": {"IN"}, "region": {"IN"},
		"tint": {tint}, "emphasis": {"standard"},
		// Without tap, a road tile has its names only as pictures of letters.
		"tap":       {"1"},
		"accessKey": {accessKey},
	}
	return c.get(config.TileURL+"?"+q.Encode(), "")
}
