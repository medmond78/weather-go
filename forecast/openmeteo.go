package forecast

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	apiURI = "https://api.open-meteo.com/v1/forecast"

	currentFields = "temperature_2m,apparent_temperature,relative_humidity_2m,dew_point_2m,precipitation,weather_code,cloud_cover,pressure_msl,wind_speed_10m,wind_direction_10m,visibility,is_day"
	hourlyFields  = currentFields + ",precipitation_probability"
	dailyFields   = "weather_code,temperature_2m_max,temperature_2m_min,apparent_temperature_max,apparent_temperature_min,relative_humidity_2m_mean,dew_point_2m_mean,precipitation_sum,precipitation_probability_max,cloud_cover_mean,pressure_msl_mean,wind_speed_10m_max,wind_direction_10m_dominant,visibility_mean,sunrise,sunset"

	// forecastDays is today plus the seven days after it.
	forecastDays = 8
	// hourlyLimit is how many hours, starting with the current one, are returned.
	hourlyLimit = 48
	// hoursAhead is how far ahead the hourly summary looks.
	hoursAhead = 16
)

// apiUnits holds the Open-Meteo parameters for one of our unit systems.
type apiUnits struct {
	temperature   string
	speed         string
	precipitation string
	// visibility divides the API's visibility, which is in feet when
	// precipitation is in inches and in meters otherwise.
	visibility float64
}

var apiUnitFormats = map[string]apiUnits{
	"us":  {"fahrenheit", "mph", "inch", 5280},
	"si":  {"celsius", "ms", "mm", 1000},
	"ca":  {"celsius", "kmh", "mm", 1000},
	"uk":  {"celsius", "mph", "mm", 1000},
	"uk2": {"celsius", "mph", "mm", 1609.344},
}

// condition describes a WMO weather code.
type condition struct {
	code       int
	summary    string
	icon       string
	precipType string
}

// conditions lists the WMO weather codes Open-Meteo reports, from mildest to
// most severe.
var conditions = []condition{
	{0, "Clear", "clear", ""},
	{1, "Mostly Clear", "clear", ""},
	{2, "Partly Cloudy", "partly-cloudy", ""},
	{3, "Overcast", "cloudy", ""},
	{45, "Foggy", "fog", ""},
	{48, "Freezing Fog", "fog", ""},
	{51, "Light Drizzle", "rain", "rain"},
	{53, "Drizzle", "rain", "rain"},
	{55, "Heavy Drizzle", "rain", "rain"},
	{80, "Light Showers", "rain", "rain"},
	{61, "Light Rain", "rain", "rain"},
	{81, "Showers", "rain", "rain"},
	{63, "Rain", "rain", "rain"},
	{77, "Snow Grains", "snow", "snow"},
	{85, "Light Snow Showers", "snow", "snow"},
	{71, "Light Snow", "snow", "snow"},
	{73, "Snow", "snow", "snow"},
	{82, "Heavy Showers", "rain", "rain"},
	{65, "Heavy Rain", "rain", "rain"},
	{56, "Light Freezing Drizzle", "sleet", "freezing rain"},
	{57, "Freezing Drizzle", "sleet", "freezing rain"},
	{66, "Light Freezing Rain", "sleet", "freezing rain"},
	{86, "Heavy Snow Showers", "snow", "snow"},
	{75, "Heavy Snow", "snow", "snow"},
	{67, "Freezing Rain", "sleet", "freezing rain"},
	{95, "Thunderstorm", "thunderstorm", "rain"},
	{96, "Thunderstorm with Hail", "thunderstorm", "rain"},
	{97, "Heavy Thunderstorm", "thunderstorm", "rain"},
	{99, "Thunderstorm with Heavy Hail", "thunderstorm", "rain"},
}

// severity returns the index of a weather code in conditions, or -1.
func severity(code int) int {
	for i, c := range conditions {
		if c.code == code {
			return i
		}
	}
	return -1
}

func getCondition(code int, isDay bool) condition {
	i := severity(code)
	if i < 0 {
		return condition{code: code, summary: "Unknown", precipType: "rain"}
	}

	c := conditions[i]
	if c.icon == "clear" || c.icon == "partly-cloudy" {
		if isDay {
			c.icon += "-day"
		} else {
			c.icon += "-night"
		}
	}
	if c.precipType == "" {
		// Precipitation can still be measured under a dry weather code.
		c.precipType = "rain"
	}
	return c
}

// apiResponse is the response from the Open-Meteo forecast API. Each hourly
// and daily field is a list with one value per entry in Time.
type apiResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	UTCOffset float64 `json:"utc_offset_seconds"`
	Timezone  string  `json:"timezone"`

	Current struct {
		Time                int64   `json:"time"`
		Interval            float64 `json:"interval"`
		Temperature         float64 `json:"temperature_2m"`
		ApparentTemperature float64 `json:"apparent_temperature"`
		Humidity            float64 `json:"relative_humidity_2m"`
		DewPoint            float64 `json:"dew_point_2m"`
		Precipitation       float64 `json:"precipitation"`
		WeatherCode         int     `json:"weather_code"`
		CloudCover          float64 `json:"cloud_cover"`
		Pressure            float64 `json:"pressure_msl"`
		WindSpeed           float64 `json:"wind_speed_10m"`
		WindBearing         float64 `json:"wind_direction_10m"`
		Visibility          float64 `json:"visibility"`
		IsDay               int     `json:"is_day"`
	} `json:"current"`

	Hourly struct {
		Time                []int64   `json:"time"`
		Temperature         []float64 `json:"temperature_2m"`
		ApparentTemperature []float64 `json:"apparent_temperature"`
		Humidity            []float64 `json:"relative_humidity_2m"`
		DewPoint            []float64 `json:"dew_point_2m"`
		Precipitation       []float64 `json:"precipitation"`
		PrecipProbability   []float64 `json:"precipitation_probability"`
		WeatherCode         []int     `json:"weather_code"`
		CloudCover          []float64 `json:"cloud_cover"`
		Pressure            []float64 `json:"pressure_msl"`
		WindSpeed           []float64 `json:"wind_speed_10m"`
		WindBearing         []float64 `json:"wind_direction_10m"`
		Visibility          []float64 `json:"visibility"`
		IsDay               []int     `json:"is_day"`
	} `json:"hourly"`

	Daily struct {
		Time                   []int64   `json:"time"`
		WeatherCode            []int     `json:"weather_code"`
		TemperatureMax         []float64 `json:"temperature_2m_max"`
		TemperatureMin         []float64 `json:"temperature_2m_min"`
		ApparentTemperatureMax []float64 `json:"apparent_temperature_max"`
		ApparentTemperatureMin []float64 `json:"apparent_temperature_min"`
		Humidity               []float64 `json:"relative_humidity_2m_mean"`
		DewPoint               []float64 `json:"dew_point_2m_mean"`
		Precipitation          []float64 `json:"precipitation_sum"`
		PrecipProbability      []float64 `json:"precipitation_probability_max"`
		CloudCover             []float64 `json:"cloud_cover_mean"`
		Pressure               []float64 `json:"pressure_msl_mean"`
		WindSpeed              []float64 `json:"wind_speed_10m_max"`
		WindBearing            []float64 `json:"wind_direction_10m_dominant"`
		Visibility             []float64 `json:"visibility_mean"`
		Sunrise                []int64   `json:"sunrise"`
		Sunset                 []int64   `json:"sunset"`
	} `json:"daily"`
}

// Get performs a request to get the forecast data for a location.
func Get(data Request) (forecast Forecast, err error) {
	units, err := resolveUnits(data.Units, data.CountryCode)
	if err != nil {
		return forecast, err
	}

	params := url.Values{
		"latitude":           {strconv.FormatFloat(data.Latitude, 'f', -1, 64)},
		"longitude":          {strconv.FormatFloat(data.Longitude, 'f', -1, 64)},
		"current":            {currentFields},
		"hourly":             {hourlyFields},
		"daily":              {dailyFields},
		"temperature_unit":   {apiUnitFormats[units].temperature},
		"wind_speed_unit":    {apiUnitFormats[units].speed},
		"precipitation_unit": {apiUnitFormats[units].precipitation},
		"timeformat":         {"unixtime"},
		"timezone":           {"auto"},
		"forecast_days":      {strconv.Itoa(forecastDays)},
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(apiURI + "?" + params.Encode())
	if err != nil {
		return forecast, fmt.Errorf("forecast request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Reason string `json:"reason"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil || apiErr.Reason == "" {
			return forecast, fmt.Errorf("forecast request failed with status: %s", resp.Status)
		}
		return forecast, fmt.Errorf("forecast API response error: %s", apiErr.Reason)
	}

	var api apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&api); err != nil {
		return forecast, fmt.Errorf("decoding forecast response failed: %v", err)
	}

	return api.forecast(units), nil
}

// resolveUnits validates a unit system, choosing one by country for "auto".
func resolveUnits(units, countryCode string) (string, error) {
	if units == "auto" {
		switch strings.ToUpper(countryCode) {
		case "US":
			return "us", nil
		case "CA":
			return "ca", nil
		case "GB":
			return "uk2", nil
		}
		return "si", nil
	}

	if _, ok := apiUnitFormats[units]; !ok {
		return "", fmt.Errorf("unknown units %q, use one of: auto, us, si, ca, uk2", units)
	}
	return units, nil
}

// forecast converts the API response, which must have been requested in units.
func (r apiResponse) forecast(units string) Forecast {
	f := Forecast{
		Currently: r.current(units),
		Daily:     TimeDelimited{Data: r.daily(units)},
		Flags:     Flags{Units: units},
		Hourly:    TimeDelimited{Data: r.hourly(units)},
		Latitude:  r.Latitude,
		Longitude: r.Longitude,
		Offset:    r.UTCOffset / 3600,
		Timezone:  r.Timezone,
	}

	if len(f.Hourly.Data) > 0 {
		// The API has no probability for the current conditions.
		f.Currently.PrecipProbability = f.Hourly.Data[0].PrecipProbability
		f.Hourly.Icon = f.Hourly.Data[0].Icon
		f.Hourly.Summary = r.summarizeHours(f.location())
	}

	return f
}

func (r apiResponse) current(units string) Weather {
	c := r.Current
	cond := getCondition(c.WeatherCode, c.IsDay == 1)

	w := Weather{
		ApparentTemperature: c.ApparentTemperature,
		CloudCover:          c.CloudCover / 100,
		DewPoint:            c.DewPoint,
		Humidity:            c.Humidity / 100,
		Icon:                cond.icon,
		PrecipType:          cond.precipType,
		Pressure:            c.Pressure,
		Summary:             cond.summary,
		Temperature:         c.Temperature,
		Time:                c.Time,
		Visibility:          c.Visibility / apiUnitFormats[units].visibility,
		WindBearing:         c.WindBearing,
		WindSpeed:           c.WindSpeed,
	}
	if c.Interval > 0 {
		// Precipitation is the total over the interval, so scale it to an hour.
		w.PrecipIntensity = c.Precipitation * 3600 / c.Interval
	}
	return w
}

// firstHour returns the index of the hour that contains the current time.
func (r apiResponse) firstHour() int {
	for i, t := range r.Hourly.Time {
		if t+3600 > r.Current.Time {
			return i
		}
	}
	return len(r.Hourly.Time)
}

func (r apiResponse) hourly(units string) []Weather {
	h := r.Hourly
	hours := []Weather{}
	for i := r.firstHour(); i < len(h.Time) && len(hours) < hourlyLimit; i++ {
		cond := getCondition(h.WeatherCode[i], h.IsDay[i] == 1)
		hours = append(hours, Weather{
			ApparentTemperature: h.ApparentTemperature[i],
			CloudCover:          h.CloudCover[i] / 100,
			DewPoint:            h.DewPoint[i],
			Humidity:            h.Humidity[i] / 100,
			Icon:                cond.icon,
			PrecipIntensity:     h.Precipitation[i],
			PrecipProbability:   h.PrecipProbability[i] / 100,
			PrecipType:          cond.precipType,
			Pressure:            h.Pressure[i],
			Summary:             cond.summary,
			Temperature:         h.Temperature[i],
			Time:                h.Time[i],
			Visibility:          h.Visibility[i] / apiUnitFormats[units].visibility,
			WindBearing:         h.WindBearing[i],
			WindSpeed:           h.WindSpeed[i],
		})
	}
	return hours
}

// summarizeHours describes the most severe weather in the coming hours.
func (r apiResponse) summarizeHours(loc *time.Location) string {
	first := r.firstHour()
	worst, same := first, true
	for i := first; i < len(r.Hourly.Time) && i < first+hoursAhead; i++ {
		if r.Hourly.WeatherCode[i] != r.Hourly.WeatherCode[first] {
			same = false
		}
		if severity(r.Hourly.WeatherCode[i]) > severity(r.Hourly.WeatherCode[worst]) {
			worst = i
		}
	}

	summary := getCondition(r.Hourly.WeatherCode[worst], true).summary
	if same {
		return fmt.Sprintf("%s for the next %d hours.", summary, hoursAhead)
	}
	if worst == first {
		return fmt.Sprintf("Worst of the next %d hours: %s now.", hoursAhead, summary)
	}
	return fmt.Sprintf("Worst of the next %d hours: %s around %s.", hoursAhead, summary, time.Unix(r.Hourly.Time[worst], 0).In(loc).Format("3pm"))
}

func (r apiResponse) daily(units string) []Weather {
	d := r.Daily
	days := []Weather{}
	for i := range d.Time {
		cond := getCondition(d.WeatherCode[i], true)
		maxTime, minTime := r.extremeTimes(i)
		days = append(days, Weather{
			ApparentTemperatureMax: d.ApparentTemperatureMax[i],
			ApparentTemperatureMin: d.ApparentTemperatureMin[i],
			CloudCover:             d.CloudCover[i] / 100,
			DewPoint:               d.DewPoint[i],
			Humidity:               d.Humidity[i] / 100,
			Icon:                   cond.icon,
			PrecipIntensity:        d.Precipitation[i] / 24,
			PrecipProbability:      d.PrecipProbability[i] / 100,
			PrecipType:             cond.precipType,
			Pressure:               d.Pressure[i],
			Summary:                cond.summary,
			SunriseTime:            d.Sunrise[i],
			SunsetTime:             d.Sunset[i],
			TemperatureMax:         d.TemperatureMax[i],
			TemperatureMaxTime:     maxTime,
			TemperatureMin:         d.TemperatureMin[i],
			TemperatureMinTime:     minTime,
			Time:                   d.Time[i],
			Visibility:             d.Visibility[i] / apiUnitFormats[units].visibility,
			WindBearing:            d.WindBearing[i],
			WindSpeed:              d.WindSpeed[i],
		})
	}
	return days
}

// extremeTimes finds the warmest and coldest hours of a day, which the API
// only gives temperatures for.
func (r apiResponse) extremeTimes(day int) (maxTime, minTime int64) {
	max, min := -1, -1
	for i, t := range r.Hourly.Time {
		if t < r.Daily.Time[day] {
			continue
		}
		if day+1 < len(r.Daily.Time) && t >= r.Daily.Time[day+1] {
			break
		}
		if max < 0 || r.Hourly.Temperature[i] > r.Hourly.Temperature[max] {
			max = i
		}
		if min < 0 || r.Hourly.Temperature[i] < r.Hourly.Temperature[min] {
			min = i
		}
	}
	if max < 0 {
		return r.Daily.Time[day], r.Daily.Time[day]
	}
	return r.Hourly.Time[max], r.Hourly.Time[min]
}
