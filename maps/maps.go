// Package maps gets Apple Maps data as Mapbox Vector Tiles and a MapLibre style for them.
// It is what other programs import.
package maps

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/krishnassh/darwin-maps-server/mapkit"
	"github.com/krishnassh/darwin-maps-server/mvt"
	"github.com/krishnassh/darwin-maps-server/tile"
)

// ErrAddress is returned for a tile that cannot exist.
var ErrAddress = errors.New("bad tile address")

// Maps fetches tiles, keeping an access key until it expires. It is safe for concurrent use.
type Maps struct {
	client *mapkit.Client

	mu      sync.Mutex
	key     string
	expires time.Time
}

// New returns a Maps with no key yet; the first tile gets one.
func New() *Maps {
	return &Maps{client: mapkit.NewClient()}
}

// Warm gets an access key ahead of the first tile, which would otherwise wait for it.
func (m *Maps) Warm() error {
	_, err := m.accessKey()
	return err
}

// Tile returns the vector tile of a kind ("standard", "road" or "poi") in a tint ("light"
// or "dark"). Errors do not contain the access key, so they can be logged.
func (m *Maps) Tile(ctx context.Context, tint, kind string, z, x, y int) ([]byte, error) {
	if !validTint(tint) || kind != "standard" && kind != "road" && kind != "poi" ||
		z < 0 || z > 22 || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		return nil, ErrAddress
	}
	key, err := m.accessKey()
	if err != nil {
		return nil, err
	}
	data, err := m.client.WithContext(ctx).Tile(key, tint, kind, z, x, y)
	if err != nil {
		return nil, redact(err, key)
	}
	decoded, err := tile.Decode(data, z)
	if err != nil {
		return nil, err
	}
	return mvt.Encode(decoded), nil
}

// Image returns the PNG that a tile's "icon" property names, twice its size in points.
// No image is nil.
func (m *Maps) Image(ctx context.Context, tint, name string) ([]byte, error) {
	service, query, ok := imageQuery(name)
	if !ok || !validTint(tint) {
		return nil, ErrAddress
	}
	key, err := m.accessKey()
	if err != nil {
		return nil, err
	}
	data, err := m.client.WithContext(ctx).Image(key, tint, service, query)
	if err != nil {
		return nil, redact(err, key)
	}
	return data, nil
}

var (
	placeName  = regexp.MustCompile(`^\d{1,6}:-?\d{1,12}(,\d{1,6}:-?\d{1,12}){0,40}$`)
	shieldName = regexp.MustCompile(`^(\d{1,18})/(\d{1,3})/(\d{1,3})/([^/]{1,24})$`)
)

// imageQuery turns an image's name into the request for it, refusing anything else.
func imageQuery(name string) (string, url.Values, bool) {
	if attributes, ok := strings.CutPrefix(name, mvt.PlaceImage); ok && placeName.MatchString(attributes) {
		return "icon", url.Values{"subtype": {"poi"}, "zoom": {"11"}, "attributes": {attributes}}, true
	}
	if rest, ok := strings.CutPrefix(name, mvt.ShieldImage); ok {
		if p := shieldName.FindStringSubmatch(rest); p != nil {
			return "shield", url.Values{"id": {p[1]}, "variant": {p[2]}, "sizeGroup": {p[3]}, "text": {p[4]}}, true
		}
	}
	return "", nil, false
}

// redact removes the key from an error, which can hold the request URL.
func redact(err error, key string) error {
	return errors.New(strings.ReplaceAll(err.Error(), url.QueryEscape(key), "REDACTED"))
}

func validTint(tint string) bool { return tint == "light" || tint == "dark" }

func (m *Maps) accessKey() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if time.Until(m.expires) > time.Minute {
		return m.key, nil
	}
	token, err := m.client.FetchToken()
	if err != nil {
		return "", err
	}
	keys, err := m.client.Bootstrap(token)
	if err != nil {
		return "", err
	}
	// The key starts with the Unix time it expires at.
	prefix, _, _ := strings.Cut(keys.AccessKey, "_")
	unix, err := strconv.ParseInt(prefix, 10, 64)
	if err != nil {
		unix = time.Now().Add(10 * time.Minute).Unix()
	}
	m.key, m.expires = keys.AccessKey, time.Unix(unix, 0)
	return m.key, nil
}
