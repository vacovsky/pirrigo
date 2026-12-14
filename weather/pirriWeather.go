package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/vacovsky/pirrigo/logging"
	"github.com/vacovsky/pirrigo/settings"
	"go.uber.org/zap"
)

var instance *Weather
var once sync.Once

// Weather fetches current weather via Open-Meteo (free, no API key).
type Weather struct {
	lock sync.Mutex
}

// Service returns the Weather singleton.
func Service() *Weather {
	once.Do(func() {
		instance = &Weather{lock: sync.Mutex{}}
	})
	return instance
}

type CurrentWeatherResponse struct {
	Temperature    float64 `json:"temperature_2m"`
	WindSpeed      float64 `json:"wind_speed_10m"`
	WeatherCode    int     `json:"weather_code"`
	Precipitation  float64 `json:"precipitation"`
	RelativeHumidity float64 `json:"relative_humidity_2m"`
	Status         string
}

// Current returns current weather. Uses Open-Meteo (no API key needed).
func (w *Weather) Current() CurrentWeatherResponse {
	set := settings.Service()
	logger := logging.Service()

	weather := CurrentWeatherResponse{Status: "Error"}

	if set.Weather.Latitude == 0 || set.Weather.Longitude == 0 {
		logger.LogEvent("Weather: no coordinates configured",
			zap.Float64("lat", set.Weather.Latitude),
			zap.Float64("lon", set.Weather.Longitude))
		return weather
	}

	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m,wind_speed_10m,weather_code,precipitation,relative_humidity_2m&temperature_unit=fahrenheit&wind_speed_unit=mph",
		set.Weather.Latitude, set.Weather.Longitude)

	resp, err := http.Get(url)
	if err != nil {
		logger.LogError("Unable to obtain weather", zap.String("error", err.Error()))
		return weather
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.LogError("Unable to read weather response", zap.String("error", err.Error()))
		return weather
	}

	// ponytail: minimal unmarshal — only pull the current block we care about
	var raw struct {
		Current struct {
			Temperature    float64 `json:"temperature_2m"`
			WindSpeed      float64 `json:"wind_speed_10m"`
			WeatherCode    int     `json:"weather_code"`
			Precipitation  float64 `json:"precipitation"`
			RelativeHumidity float64 `json:"relative_humidity_2m"`
		} `json:"current"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		logger.LogError("Unable to unmarshal weather JSON", zap.String("error", err.Error()))
		return weather
	}

	weather.Temperature = raw.Current.Temperature
	weather.WindSpeed = raw.Current.WindSpeed
	weather.WeatherCode = raw.Current.WeatherCode
	weather.Precipitation = raw.Current.Precipitation
	weather.RelativeHumidity = raw.Current.RelativeHumidity
	weather.Status = "Success"
	return weather
}

// ---------- Tempest rain-skip (via Home Assistant, LAN-only) ----------

type RainStatus struct {
	Skip      bool    `json:"skip"`
	Precip    float64 `json:"precip_in"`
	Intensity float64 `json:"intensity_in_hr"`
	Fresh     bool    `json:"fresh"`
	Threshold float64 `json:"threshold_in"`
	Reason    string  `json:"reason"`
}

// ponytail: station updates ~60s, max observed gap 599s (frost-alert findings) — 30 min is a safe down-threshold
const rainStaleAge = 30 * time.Minute

// decideRainSkip is the pure decision logic (unit-tested in pirriWeather_test.go).
func decideRainSkip(precip, intensity float64, fresh bool, thresholdIn float64) (bool, string) {
	if !fresh {
		return false, "station data stale or unavailable"
	}
	if intensity >= 0.02 {
		return true, fmt.Sprintf("raining now (%.3f in/hr)", intensity)
	}
	if precip >= thresholdIn {
		return true, fmt.Sprintf("recent rain (%.3f in >= %.3f in)", precip, thresholdIn)
	}
	return false, "dry"
}

// RainSkip checks the yard's WeatherFlow Tempest station through the local
// Home Assistant API and decides whether scheduled watering should be skipped.
// Fail-open everywhere: no token, unreachable HA, stale or unparseable data →
// water normally. Irrigation must never silently stop because a weather source
// is down.
func (w *Weather) RainSkip() RainStatus {
	haURL := os.Getenv("PIRRIGO_HA_URL")
	if haURL == "" {
		return RainStatus{Reason: "HA URL not configured (PIRRIGO_HA_URL)"}
	}
	token := os.Getenv("PIRRIGO_HA_TOKEN")
	if token == "" {
		return RainStatus{Reason: "HA token not configured (PIRRIGO_HA_TOKEN)"}
	}
	sensor := os.Getenv("PIRRIGO_TEMPEST_SENSOR")
	if sensor == "" {
		return RainStatus{Reason: "Tempest sensor not configured (PIRRIGO_TEMPEST_SENSOR)"}
	}
	threshold := 0.05
	if v := os.Getenv("PIRRIGO_RAIN_SKIP_IN"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			threshold = f
		}
	}

	precip, intensity, fresh, err := rainFromHA(haURL, token, sensor)
	if err != nil {
		logging.Service().LogError("Rain-skip: unable to read Tempest via HA",
			zap.String("error", err.Error()))
		return RainStatus{Threshold: threshold, Reason: "HA error: " + err.Error()}
	}
	skip, reason := decideRainSkip(precip, intensity, fresh, threshold)
	return RainStatus{Skip: skip, Precip: precip, Intensity: intensity, Fresh: fresh, Threshold: threshold, Reason: reason}
}

func rainFromHA(haURL, token, sensor string) (precip, intensity float64, fresh bool, err error) {
	client := &http.Client{Timeout: 5 * time.Second}
	get := func(entity string) (float64, time.Time, error) {
		req, err := http.NewRequest("GET", haURL+"/api/states/sensor."+sensor+"_"+entity, nil)
		if err != nil {
			return 0, time.Time{}, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			return 0, time.Time{}, err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return 0, time.Time{}, err
		}
		if resp.StatusCode != 200 {
			return 0, time.Time{}, fmt.Errorf("HA returned %d for %s", resp.StatusCode, entity)
		}
		var s struct {
			State       string    `json:"state"`
			LastUpdated time.Time `json:"last_updated"`
		}
		if err := json.Unmarshal(body, &s); err != nil {
			return 0, time.Time{}, err
		}
		v, err := strconv.ParseFloat(s.State, 64)
		if err != nil {
			return 0, time.Time{}, fmt.Errorf("state %q not a number", s.State)
		}
		return v, s.LastUpdated, nil
	}

	precip, precipUpd, err1 := get("precipitation")
	intensity, intensityUpd, err2 := get("precipitation_intensity")
	if err1 != nil {
		return 0, 0, false, err1
	}
	if err2 != nil {
		// intensity is best-effort; precip alone can still drive the decision
		intensity = 0
		_ = err2
	}
	now := time.Now()
	// ponytail: intensity is event-driven (only updates while it rains) so it goes
	// stale in dry spells — freshness keys off the precip total (updates ~every
	// minute); a stale intensity reading is treated as 0, not as "station down".
	fresh = now.Sub(precipUpd) <= rainStaleAge
	if now.Sub(intensityUpd) > rainStaleAge {
		intensity = 0
	}
	return precip, intensity, fresh, nil
}
