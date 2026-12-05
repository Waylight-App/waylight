package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"waylight/internal/modules/weather/domain"
	"waylight/internal/shared/kernel"
)

// Default Open-Meteo endpoints.
const (
	DefaultForecastURL  = "https://api.open-meteo.com/v1/forecast"
	DefaultGeocodingURL = "https://geocoding-api.open-meteo.com/v1/search"
	forecastDays        = 5
	forecastHours       = 24
	maxPlaces           = 6
	maxResponseBytes    = 1 << 20
)

// OpenMeteo implements usecase.ForecastProvider against the Open-Meteo API.
type OpenMeteo struct {
	client       *http.Client
	forecastURL  string
	geocodingURL string
}

// NewOpenMeteo returns a client. Base URLs are injectable for tests.
func NewOpenMeteo(client *http.Client, forecastURL, geocodingURL string) *OpenMeteo {
	return &OpenMeteo{client: client, forecastURL: forecastURL, geocodingURL: geocodingURL}
}

// forecastPayload is the subset of the Open-Meteo forecast response we use.
type forecastPayload struct {
	Timezone string `json:"timezone"`
	// UTCOffset is the place's offset; daily times come as local wall clock times without it.
	UTCOffset int `json:"utc_offset_seconds"`
	Current   struct {
		Temperature         float64 `json:"temperature_2m"`
		ApparentTemperature float64 `json:"apparent_temperature"`
		Humidity            float64 `json:"relative_humidity_2m"`
		WindSpeed           float64 `json:"wind_speed_10m"`
		// WindDirection is absent when the service has no value; a pointer keeps "north" (0) apart from "unknown".
		WindDirection *float64 `json:"wind_direction_10m"`
		WeatherCode   int      `json:"weather_code"`
		IsDay         int      `json:"is_day"`
	} `json:"current"`
	Hourly struct {
		Time          []string   `json:"time"`
		Temperature   []float64  `json:"temperature_2m"`
		WeatherCode   []int      `json:"weather_code"`
		Probability   []*float64 `json:"precipitation_probability"`
		Precipitation []*float64 `json:"precipitation"`
	} `json:"hourly"`
	Daily struct {
		Time           []string   `json:"time"`
		WeatherCode    []int      `json:"weather_code"`
		TemperatureMax []float64  `json:"temperature_2m_max"`
		TemperatureMin []float64  `json:"temperature_2m_min"`
		Precipitation  []*float64 `json:"precipitation_probability_max"`
		Sunrise        []string   `json:"sunrise"`
		Sunset         []string   `json:"sunset"`
	} `json:"daily"`
}

// Forecast fetches current conditions and a 5-day outlook.
func (o *OpenMeteo) Forecast(ctx context.Context, loc domain.Location) (domain.Forecast, error) {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(loc.Lat(), 'f', 2, 64))
	q.Set("longitude", strconv.FormatFloat(loc.Lon(), 'f', 2, 64))
	q.Set("current", "temperature_2m,apparent_temperature,relative_humidity_2m,wind_speed_10m,wind_direction_10m,weather_code,is_day")
	q.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,sunrise,sunset")
	q.Set("hourly", "temperature_2m,weather_code,precipitation_probability,precipitation")
	// One hour more than the forecast keeps: the last one only carries the
	// precipitation of the hour before it.
	q.Set("forecast_hours", strconv.Itoa(forecastHours+1))
	q.Set("timezone", "auto")
	q.Set("forecast_days", strconv.Itoa(forecastDays))
	var p forecastPayload
	if err := o.getJSON(ctx, o.forecastURL+"?"+q.Encode(), &p); err != nil {
		return domain.Forecast{}, err
	}
	f := domain.Forecast{
		Location: loc, Timezone: p.Timezone,
		Current: domain.Current{
			Temperature: p.Current.Temperature, ApparentTemperature: p.Current.ApparentTemperature,
			Humidity: p.Current.Humidity, WindSpeed: p.Current.WindSpeed,
			WeatherCode: p.Current.WeatherCode, IsDay: p.Current.IsDay == 1,
		},
	}
	if p.Current.WindDirection != nil {
		f.Current.WindDirection = domain.NormalizeDegrees(*p.Current.WindDirection)
		f.Current.HasWindDirection = true
	}
	d := p.Daily
	zone := time.FixedZone("", p.UTCOffset)
	h := p.Hourly
	// Open-Meteo reports precipitation, its probability and the weather code
	// for the hour before each timestamp, the temperature at it. A domain hour
	// starts at its time, so it takes the precipitation fields of the next
	// timestamp.
	for i := range h.Time {
		next := i + 1
		if next >= len(h.Time) || next >= len(h.Temperature) || next >= len(h.WeatherCode) {
			break
		}
		at := localTime(h.Time, i, zone)
		if at.IsZero() {
			continue
		}
		f.Hours = append(f.Hours, domain.Hour{
			Time: at, Temperature: h.Temperature[i], WeatherCode: h.WeatherCode[next],
			PrecipitationProbability: valueAt(h.Probability, next), Precipitation: valueAt(h.Precipitation, next),
		})
	}
	for i, day := range d.Time {
		if i >= len(d.WeatherCode) || i >= len(d.TemperatureMax) || i >= len(d.TemperatureMin) {
			break
		}
		date, err := time.Parse(time.DateOnly, day)
		if err != nil {
			return domain.Forecast{}, fmt.Errorf("parse forecast date %q: %w", day, err)
		}
		precip := valueAt(d.Precipitation, i)
		f.Days = append(f.Days, domain.Day{
			Date: date, WeatherCode: d.WeatherCode[i], TemperatureMax: d.TemperatureMax[i],
			TemperatureMin: d.TemperatureMin[i], PrecipitationProbability: precip,
			Sunrise: localTime(d.Sunrise, i, zone), Sunset: localTime(d.Sunset, i, zone),
		})
	}
	return f, nil
}

// valueAt is the i-th value, 0 when it is missing or null.
func valueAt(values []*float64, i int) float64 {
	if i >= len(values) || values[i] == nil {
		return 0
	}
	return *values[i]
}

// localTime reads the i-th wall clock time ("2026-11-10T07:58") in the
// place's zone; zero when it is missing, as on polar days.
func localTime(values []string, i int, zone *time.Location) time.Time {
	if i >= len(values) {
		return time.Time{}
	}
	t, err := time.ParseInLocation("2006-01-02T15:04", values[i], zone)
	if err != nil {
		return time.Time{}
	}
	return t
}

type geocodingPayload struct {
	Results []struct {
		Name      string  `json:"name"`
		Admin1    string  `json:"admin1"`
		Country   string  `json:"country"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

// SearchPlaces looks up places by name; names of regions and countries come
// in the given language ("en", "de").
func (o *OpenMeteo) SearchPlaces(ctx context.Context, query, language string) ([]domain.Place, error) {
	q := url.Values{}
	q.Set("name", query)
	q.Set("count", strconv.Itoa(maxPlaces))
	q.Set("language", language)
	q.Set("format", "json")
	var p geocodingPayload
	if err := o.getJSON(ctx, o.geocodingURL+"?"+q.Encode(), &p); err != nil {
		return nil, err
	}
	places := make([]domain.Place, 0, len(p.Results))
	for _, r := range p.Results {
		places = append(places, domain.Place{Name: r.Name, Region: r.Admin1, Country: r.Country, Lat: r.Latitude, Lon: r.Longitude})
	}
	return places, nil
}

func (o *OpenMeteo) getJSON(ctx context.Context, rawURL string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	res, err := o.client.Do(req)
	if err != nil {
		return fmt.Errorf("open-meteo request: %w: %w", kernel.ErrUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("open-meteo returned %s: %w", res.Status, kernel.ErrUnavailable)
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, maxResponseBytes)).Decode(dst); err != nil {
		return fmt.Errorf("decode open-meteo response: %w", err)
	}
	return nil
}
