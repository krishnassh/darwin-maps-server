// Package config holds the fixed values used to talk to Apple Maps.
package config

import "time"

const (
	MapsURL      = "https://maps.apple.com/"
	BootstrapURL = "https://cdn.apple-mapkit.com/ma/bootstrap?apiVersion=2&mkjsVersion=6.1.210&poi=1"

	TileURL = "https://cdn.apple-mapkit.com/md/v1/vtile"

	ImageURL = "https://cdn.apple-mapkit.com/md/v1"

	SatelliteURL = "https://sat-cdn.apple-mapkit.com/tile"
	OverlayURL   = "https://cdn.apple-mapkit.com/ti/tile"
	// SatelliteVersion is the imagery's version, from the bootstrap response.
	SatelliteVersion = "10491"

	// TileVersion is the tile data version from Apple's manifest.
	TileVersion = "2612153"

	Origin         = "https://maps.apple.com"
	Referer        = "https://maps.apple.com/"
	UserAgent      = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36"
	AcceptLanguage = "en-US,en;q=0.9"

	Timeout = 15 * time.Second
)
