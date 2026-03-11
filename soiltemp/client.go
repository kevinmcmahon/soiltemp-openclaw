package soiltemp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var zipRE = regexp.MustCompile(`^\d{5}$`)

type Unit string

const (
	UnitCelsius    Unit = "celsius"
	UnitFahrenheit Unit = "fahrenheit"
)

type Client struct {
	HTTPClient *http.Client
}

func New() *Client {
	return &Client{
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type LatestSoilTemp struct {
	ZIP                 string  `json:"zip"`
	Latitude            float64 `json:"latitude"`
	Longitude           float64 `json:"longitude"`
	Timezone            string  `json:"timezone"`
	Time                string  `json:"time"`
	Unit                string  `json:"unit"`
	SoilTemperature0cm  float64 `json:"soil_temperature_0cm"`
	SoilTemperature6cm  float64 `json:"soil_temperature_6cm"`
	SoilTemperature18cm float64 `json:"soil_temperature_18cm"`
	SoilTemperature54cm float64 `json:"soil_temperature_54cm"`
}

type geocodeResponse struct {
	Results []struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Timezone  string  `json:"timezone"`
		Name      string  `json:"name"`
		Country   string  `json:"country"`
	} `json:"results"`
}

type forecastResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
	Hourly    struct {
		Time                []string  `json:"time"`
		SoilTemperature0cm  []float64 `json:"soil_temperature_0cm"`
		SoilTemperature6cm  []float64 `json:"soil_temperature_6cm"`
		SoilTemperature18cm []float64 `json:"soil_temperature_18cm"`
		SoilTemperature54cm []float64 `json:"soil_temperature_54cm"`
	} `json:"hourly"`
}

func NormalizeZIP(zip string) (string, error) {
	zip = strings.TrimSpace(zip)
	if !zipRE.MatchString(zip) {
		return "", fmt.Errorf("zip must be a 5-digit US ZIP code")
	}
	return zip, nil
}

func NormalizeUnit(unit string) (Unit, error) {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "", "c", "celsius":
		return UnitCelsius, nil
	case "f", "fahrenheit":
		return UnitFahrenheit, nil
	default:
		return "", fmt.Errorf("unit must be one of: c, celsius, f, fahrenheit")
	}
}

func (c *Client) LatestByZIP(ctx context.Context, zip string, unit Unit) (*LatestSoilTemp, error) {
	zip, err := NormalizeZIP(zip)
	if err != nil {
		return nil, err
	}

	lat, lon, err := c.geocodeZIP(ctx, zip)
	if err != nil {
		return nil, err
	}

	fc, err := c.latestForecast(ctx, lat, lon, unit)
	if err != nil {
		return nil, err
	}

	if len(fc.Hourly.Time) == 0 ||
		len(fc.Hourly.SoilTemperature0cm) == 0 ||
		len(fc.Hourly.SoilTemperature6cm) == 0 ||
		len(fc.Hourly.SoilTemperature18cm) == 0 ||
		len(fc.Hourly.SoilTemperature54cm) == 0 {
		return nil, fmt.Errorf("forecast response missing soil temperature data")
	}

	return &LatestSoilTemp{
		ZIP:                 zip,
		Latitude:            fc.Latitude,
		Longitude:           fc.Longitude,
		Timezone:            fc.Timezone,
		Time:                fc.Hourly.Time[0],
		Unit:                string(unit),
		SoilTemperature0cm:  fc.Hourly.SoilTemperature0cm[0],
		SoilTemperature6cm:  fc.Hourly.SoilTemperature6cm[0],
		SoilTemperature18cm: fc.Hourly.SoilTemperature18cm[0],
		SoilTemperature54cm: fc.Hourly.SoilTemperature54cm[0],
	}, nil
}

func (c *Client) geocodeZIP(ctx context.Context, zip string) (float64, float64, error) {
	q := url.Values{}
	q.Set("name", zip)
	q.Set("count", "1")
	q.Set("countryCode", "US")
	q.Set("format", "json")

	u := "https://geocoding-api.open-meteo.com/v1/search?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, 0, err
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("geocoding failed: %s", resp.Status)
	}

	var out geocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, 0, err
	}
	if len(out.Results) == 0 {
		return 0, 0, fmt.Errorf("no geocoding result for zip %s", zip)
	}

	r := out.Results[0]
	return r.Latitude, r.Longitude, nil
}

func (c *Client) latestForecast(ctx context.Context, lat, lon float64, unit Unit) (*forecastResponse, error) {
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%f", lat))
	q.Set("longitude", fmt.Sprintf("%f", lon))
	q.Set("hourly", "soil_temperature_0cm,soil_temperature_6cm,soil_temperature_18cm,soil_temperature_54cm")
	q.Set("forecast_hours", "1")
	q.Set("timezone", "auto")

	if unit == UnitFahrenheit {
		q.Set("temperature_unit", "fahrenheit")
	}

	u := "https://api.open-meteo.com/v1/forecast?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("forecast failed: %s", resp.Status)
	}

	var out forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	return &out, nil
}
