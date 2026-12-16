// Demo: fetch a MapKit token from Apple Maps, then use it to bootstrap.
// With -serve, serve a MapLibre map of Apple's roads instead.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/krishnassh/darwin-maps-server/mapkit"
	"github.com/krishnassh/darwin-maps-server/maps"
	"github.com/krishnassh/darwin-maps-server/server"
)

func main() {
	serve := flag.String("serve", "", "address to serve the map on, such as 127.0.0.1:8080")
	flag.Parse()

	client := mapkit.NewClient()
	if *serve != "" {
		log.Printf("map on http://%s/", *serve)
		log.Fatal(http.ListenAndServe(*serve, server.New(maps.New())))
	}

	token, err := client.FetchToken()
	if err != nil {
		log.Fatalf("fetch token: %v", err)
	}

	keys, err := client.Bootstrap(token)
	if err != nil {
		log.Fatalf("bootstrap: %v", err)
	}

	fmt.Println("accessKey:", keys.AccessKey)
	fmt.Println("authToken:", keys.AuthInfo.AccessToken)
}
