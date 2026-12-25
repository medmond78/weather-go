package geocode

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	geoipURI   = "https://ipwho.is/"
	geocodeURI = "https://geocoding-api.open-meteo.com/v1/search"
)

// Geocode describes a location.
type Geocode struct {
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

// Autolocate gets the requesters geocode response based off their IP address.
func Autolocate() (geocode Geocode, err error) {
	return IPLocate("")
}

// IPLocate gets the requesters geocode response based off an IP address.
func IPLocate(ip string) (geocode Geocode, err error) {
	var resp struct {
		Geocode
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := getJSON(geoipURI+url.PathEscape(ip), &resp); err != nil {
		return geocode, fmt.Errorf("locating IP address failed: %v", err)
	}
	if !resp.Success {
		return geocode, fmt.Errorf("locating IP address failed: %s", resp.Message)
	}

	return resp.Geocode, nil
}

// Locate gets the geocode data of a location that is passed as a string.
func Locate(location string) (geocode Geocode, err error) {
	var resp struct {
		Results []struct {
			Name        string  `json:"name"`
			Region      string  `json:"admin1"`
			Country     string  `json:"country"`
			CountryCode string  `json:"country_code"`
			Latitude    float64 `json:"latitude"`
			Longitude   float64 `json:"longitude"`
		} `json:"results"`
	}
	params := url.Values{"name": {normalize(location)}, "count": {"1"}}
	if err := getJSON(geocodeURI+"?"+params.Encode(), &resp); err != nil {
		return geocode, fmt.Errorf("looking up %q failed: %v", location, err)
	}
	if len(resp.Results) == 0 {
		return geocode, fmt.Errorf("no results found for %q\nTry: a zipcode, \"city, state\" or \"city, country\"", location)
	}

	r := resp.Results[0]
	geocode = Geocode{
		City:        r.Name,
		Region:      r.Region,
		Country:     r.Country,
		CountryCode: r.CountryCode,
		Latitude:    r.Latitude,
		Longitude:   r.Longitude,
	}
	if geocode.Region == "" {
		// City states such as Singapore have no region.
		geocode.Region = r.Country
	}
	return geocode, nil
}

// normalize replaces a trailing "UK", which the geocoding API does not know,
// with the country code it does.
func normalize(location string) string {
	parts := strings.Split(location, ",")
	last := len(parts) - 1
	if last > 0 && strings.EqualFold(strings.TrimSpace(parts[last]), "UK") {
		parts[last] = " GB"
	}
	return strings.Join(parts, ",")
}

func getJSON(uri string, v interface{}) error {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(uri)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return errors.New("rate limit exceeded, try again later")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}
