// Package server serves a MapLibre map of Apple's tiles.
package server

import (
	_ "embed"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/krishnassh/darwin-maps-server/maps"
)

//go:embed map.html
var page []byte

// New returns the handler for the map page, its styles and its tiles.
func New(m *maps.Maps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /styles/{file}", func(w http.ResponseWriter, r *http.Request) {
		tint := strings.TrimSuffix(r.PathValue("file"), ".json")
		var style []byte
		var err error
		if tint == "satellite" {
			style, err = maps.SatelliteStyle("http://" + r.Host + "/raster")
		} else {
			style, err = maps.Style("http://"+r.Host+"/tiles/"+tint, tint)
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(style)
	})
	mux.HandleFunc("GET /raster/{kind}/{z}/{x}/{y}", func(w http.ResponseWriter, r *http.Request) {
		z, errZ := strconv.Atoi(r.PathValue("z"))
		x, errX := strconv.Atoi(r.PathValue("x"))
		y, errY := strconv.Atoi(r.PathValue("y"))
		if errZ != nil || errX != nil || errY != nil {
			http.Error(w, "bad tile address", http.StatusBadRequest)
			return
		}
		data, err := m.Raster(r.Context(), r.PathValue("kind"), z, x, y)
		switch {
		case errors.Is(err, maps.ErrAddress):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case err != nil:
			log.Printf("picture %s: %v", r.URL.Path, err)
			http.Error(w, "could not load picture", http.StatusBadGateway)
		case data == nil:
			http.NotFound(w, r)
		default:
			w.Header().Set("Content-Type", http.DetectContentType(data))
			w.Write(data)
		}
	})
	mux.HandleFunc("GET /images/{tint}/{name...}", func(w http.ResponseWriter, r *http.Request) {
		data, err := m.Image(r.Context(), r.PathValue("tint"), r.PathValue("name"))
		switch {
		case errors.Is(err, maps.ErrAddress):
			http.Error(w, "bad image name", http.StatusBadRequest)
		case err != nil:
			log.Printf("image %s: %v", r.URL.Path, err)
			http.Error(w, "could not load image", http.StatusBadGateway)
		case data == nil:
			http.NotFound(w, r)
		default:
			w.Header().Set("Content-Type", "image/png")
			w.Write(data)
		}
	})
	mux.HandleFunc("GET /tiles/{tint}/{kind}/{z}/{x}/{y}", func(w http.ResponseWriter, r *http.Request) {
		z, errZ := strconv.Atoi(r.PathValue("z"))
		x, errX := strconv.Atoi(r.PathValue("x"))
		y, errY := strconv.Atoi(strings.TrimSuffix(r.PathValue("y"), ".pbf"))
		if errZ != nil || errX != nil || errY != nil {
			http.Error(w, "bad tile address", http.StatusBadRequest)
			return
		}
		data, err := m.Tile(r.Context(), r.PathValue("tint"), r.PathValue("kind"), z, x, y)
		switch {
		case errors.Is(err, maps.ErrAddress):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case err != nil:
			log.Printf("tile %s: %v", r.URL.Path, err)
			http.Error(w, "could not load tile", http.StatusBadGateway)
		default:
			w.Header().Set("Content-Type", "application/vnd.mapbox-vector-tile")
			w.Write(data)
		}
	})
	return mux
}
