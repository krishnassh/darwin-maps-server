// Package models holds the data types exchanged with Apple Maps.
package models

// BootstrapResponse holds the fields we use from the MapKit bootstrap endpoint.
type BootstrapResponse struct {
	AccessKey string   `json:"accessKey"`
	AuthInfo  AuthInfo `json:"authInfo"`
}

// AuthInfo is the authInfo object inside BootstrapResponse.
type AuthInfo struct {
	AccessToken string `json:"access_token"`
}
