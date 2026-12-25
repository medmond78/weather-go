package forecast

import (
	"encoding/json"
	"math"
	"testing"
)

func TestResolveUnits(t *testing.T) {
	for _, tc := range []struct{ units, country, want string }{
		{"auto", "US", "us"},
		{"auto", "CA", "ca"},
		{"auto", "GB", "uk2"},
		{"auto", "FR", "si"},
		{"auto", "", "si"},
		{"si", "US", "si"},
	} {
		got, err := resolveUnits(tc.units, tc.country)
		if err != nil || got != tc.want {
			t.Errorf("resolveUnits(%q, %q) = %q, %v; want %q", tc.units, tc.country, got, err, tc.want)
		}
	}

	if _, err := resolveUnits("bogus", "US"); err == nil {
		t.Error("expected an error for unknown units")
	}
}

func TestUnitsMatch(t *testing.T) {
	for units := range UnitFormats {
		if _, ok := apiUnitFormats[units]; !ok {
			t.Errorf("units %q can be printed but not requested", units)
		}
	}
}

func TestConditionsHaveIcons(t *testing.T) {
	blank, _ := getIcon("")
	for _, c := range conditions {
		for _, isDay := range []bool{true, false} {
			name := getCondition(c.code, isDay).icon
			if icon, err := getIcon(name); err != nil || icon == blank {
				t.Errorf("weather code %d: no icon for %q", c.code, name)
			}
		}
	}
}

func TestForecast(t *testing.T) {
	// Two days of two hours each, a day apart, with the current time in the
	// second hour of the first day.
	const response = `{
		"utc_offset_seconds": -18000,
		"timezone": "America/New_York",
		"current": {"time": 4500, "interval": 900, "precipitation": 0.02, "weather_code": 61,
			"relative_humidity_2m": 50, "visibility": 10560, "is_day": 0},
		"hourly": {
			"time": [0, 3600, 86400, 90000],
			"temperature_2m": [40, 50, 30, 20],
			"apparent_temperature": [0, 0, 0, 0],
			"relative_humidity_2m": [0, 0, 0, 0],
			"dew_point_2m": [0, 0, 0, 0],
			"precipitation": [0, 0, 0, 0],
			"precipitation_probability": [10, 75, 0, null],
			"weather_code": [95, 61, 3, 73],
			"cloud_cover": [0, 0, 0, 0],
			"pressure_msl": [0, 0, 0, 0],
			"wind_speed_10m": [0, 0, 0, 0],
			"wind_direction_10m": [0, 0, 0, 0],
			"visibility": [0, 0, 0, null],
			"is_day": [0, 0, 1, 1]
		},
		"daily": {
			"time": [0, 86400],
			"weather_code": [61, 73],
			"temperature_2m_max": [50, 30],
			"temperature_2m_min": [40, 20],
			"apparent_temperature_max": [0, 0],
			"apparent_temperature_min": [0, 0],
			"relative_humidity_2m_mean": [0, 0],
			"dew_point_2m_mean": [0, 0],
			"precipitation_sum": [2.4, 0],
			"precipitation_probability_max": [0, 0],
			"cloud_cover_mean": [0, 0],
			"pressure_msl_mean": [0, 0],
			"wind_speed_10m_max": [0, 0],
			"wind_direction_10m_dominant": [0, 0],
			"visibility_mean": [0, 0],
			"sunrise": [0, 0],
			"sunset": [0, 0]
		}
	}`
	var api apiResponse
	if err := json.Unmarshal([]byte(response), &api); err != nil {
		t.Fatal(err)
	}
	f := api.forecast("us")

	near := func(name string, got, want float64) {
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s = %v; want %v", name, got, want)
		}
	}
	near("offset", f.Offset, -5)
	near("humidity", f.Currently.Humidity, 0.5)
	near("visibility in miles", f.Currently.Visibility, 2)
	near("hourly rate from a 15 minute total", f.Currently.PrecipIntensity, 0.08)
	near("current probability", f.Currently.PrecipProbability, 0.75)
	near("daily rate", f.Daily.Data[0].PrecipIntensity, 0.1)

	if n := len(f.Hourly.Data); n != 3 || f.Hourly.Data[0].Time != 3600 {
		t.Errorf("got %d hours starting at %d; want 3 starting at 3600", n, f.Hourly.Data[0].Time)
	}
	for i, want := range [][2]int64{{3600, 0}, {86400, 90000}} {
		if d := f.Daily.Data[i]; d.TemperatureMaxTime != want[0] || d.TemperatureMinTime != want[1] {
			t.Errorf("day %d: high at %d, low at %d; want %v", i, d.TemperatureMaxTime, d.TemperatureMinTime, want)
		}
	}
}

func TestTimesUseForecastLocation(t *testing.T) {
	// Midnight on December 26 in Paris is still December 25 in New York.
	const midnight = 1798239600
	for _, f := range []Forecast{
		{Timezone: "Europe/Paris", Offset: 1},
		{Timezone: "Not/AZone", Offset: 1},
	} {
		if got, want := epochFormatDate(midnight, f.location()), "December 26 (Saturday)"; got != want {
			t.Errorf("%s: got %q; want %q", f.Timezone, got, want)
		}
		if got, want := epochFormatHour(midnight, f.location()), "12a"; got != want {
			t.Errorf("%s: got %q; want %q", f.Timezone, got, want)
		}
	}
}
