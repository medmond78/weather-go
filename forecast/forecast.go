package forecast

import "time"

// Forecast contains the weather for a location.
type Forecast struct {
	Currently Weather       `json:"currently"`
	Daily     TimeDelimited `json:"daily"`
	Flags     Flags         `json:"flags"`
	Hourly    TimeDelimited `json:"hourly"`
	Latitude  float64       `json:"latitude"`
	Longitude float64       `json:"longitude"`
	Offset    float64       `json:"offset"`
	Timezone  string        `json:"timezone"`
}

// location returns the time zone of the forecast's location, so that its days
// and hours are shown as they are there.
func (f Forecast) location() *time.Location {
	if f.Timezone != "" {
		if loc, err := time.LoadLocation(f.Timezone); err == nil {
			return loc
		}
	}
	// The system may have no time zone database.
	return time.FixedZone("", int(f.Offset*3600))
}

// Flags describes the flags on a forecast.
type Flags struct {
	Units string `json:"units"`
}

// Weather describes details about the weather for the location.
type Weather struct {
	ApparentTemperature    float64 `json:"apparentTemperature"`
	ApparentTemperatureMax float64 `json:"apparentTemperatureMax"`
	ApparentTemperatureMin float64 `json:"apparentTemperatureMin"`
	CloudCover             float64 `json:"cloudCover"`
	DewPoint               float64 `json:"dewPoint"`
	Humidity               float64 `json:"humidity"`
	Icon                   string  `json:"icon"`
	PrecipIntensity        float64 `json:"precipIntensity"`
	PrecipProbability      float64 `json:"precipProbability"`
	PrecipType             string  `json:"precipType"`
	Pressure               float64 `json:"pressure"`
	Summary                string  `json:"summary"`
	SunriseTime            int64   `json:"sunriseTime"`
	SunsetTime             int64   `json:"sunsetTime"`
	Temperature            float64 `json:"temperature"`
	TemperatureMax         float64 `json:"temperatureMax"`
	TemperatureMaxTime     int64   `json:"temperatureMaxTime"`
	TemperatureMin         float64 `json:"temperatureMin"`
	TemperatureMinTime     int64   `json:"temperatureMinTime"`
	Time                   int64   `json:"time"`
	Visibility             float64 `json:"visibility"`
	WindBearing            float64 `json:"windBearing"`
	WindSpeed              float64 `json:"windSpeed"`
}

// TimeDelimited describes the data for the time series.
type TimeDelimited struct {
	Data    []Weather `json:"data"`
	Icon    string    `json:"icon"`
	Summary string    `json:"summary"`
}

// Request describes the location and units to get a forecast for.
type Request struct {
	Latitude  float64
	Longitude float64
	// Units is one of the UnitFormats, or "auto" to choose by CountryCode.
	Units       string
	CountryCode string
}
