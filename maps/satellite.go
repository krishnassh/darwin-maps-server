package maps

import (
	"context"
	"encoding/json"

	"github.com/krishnassh/darwin-maps-server/mapkit"
)

// The kinds of picture tile.
const (
	Imagery = "imagery" // satellite pictures, JPEG
	Overlay = "overlay" // roads, borders and names to lay over them, PNG
)

// Apple has pictures no closer than this.
const rasterZoom = 19

// Raster returns a picture tile of a kind, Imagery or Overlay. No picture is nil. Errors do
// not contain the access key.
func (m *Maps) Raster(ctx context.Context, kind string, z, x, y int) ([]byte, error) {
	fetch := map[string]func(*mapkit.Client, string, int, int, int) ([]byte, error){
		Imagery: (*mapkit.Client).Satellite,
		Overlay: (*mapkit.Client).Overlay,
	}[kind]
	if fetch == nil || z < 0 || z > rasterZoom || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		return nil, ErrAddress
	}
	key, err := m.accessKey()
	if err != nil {
		return nil, err
	}
	data, err := fetch(m.client.WithContext(ctx), key, z, x, y)
	if err != nil {
		return nil, redact(err, key)
	}
	return data, nil
}

// SatelliteStyle returns a MapLibre style of satellite pictures with names over them.
// Pictures are asked for at tiles + "/{kind}/{z}/{x}/{y}".
func SatelliteStyle(tiles string) ([]byte, error) {
	sources, layers := object{}, []object{}
	for _, kind := range []string{Imagery, Overlay} {
		sources[kind] = object{
			"type": "raster", "tiles": []string{tiles + "/" + kind + "/{z}/{x}/{y}"},
			// Large tiles, so that a screen takes a quarter as many requests.
			"tileSize": 512, "minzoom": MinZoom, "maxzoom": rasterZoom,
			"attribution": "Imagery © Apple",
		}
		layers = append(layers, object{
			"id": kind, "type": "raster", "source": kind,
			// Show each picture as soon as it arrives.
			"paint": object{"raster-fade-duration": 0},
		})
	}
	return json.Marshal(object{"version": 8, "sources": sources, "layers": layers})
}
