// ---------------------------------------------------------------------
// Module to call OPEN-METEO API
//
// Yamil Bracho
// Nov,29, 2026
// ---------------------------------------------------------------------

package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const METEO_URL = "https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current_weather=true"

// struct that contains the API response that we will use
type CurrentWeather struct {
	Time        string  `json:"time"`
	Temperature float64 `json:"temperature"`
	WindSpeed   float64 `json:"windspeed"`
}

// ---------------------------------------------------------------------
// Returns a JSON string with time, temperature and windSpeed.
// ---------------------------------------------------------------------
func GetWheather(ctx context.Context, latitude float64, longitude float64) (result *CurrentWeather, err error) {

	url := fmt.Sprintf(METEO_URL, latitude, longitude)

	// Context takes care of user cancellations (timeouts)
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Use this context in the HTHttpTP call
	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		err = fmt.Errorf("error creating HTTP Request: %w", err)
		return
	}

	// Get response from Http client
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		err = fmt.Errorf("Error connection to Open-Meteo: %w", err)
	}

	// Closes response body before exit
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("error cerrando resp.Body: %w", closeErr)
		}
	}()

	// If Http error
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("status inesperado: %s", resp.Status)
		return
	}

	// Api Response. We only focues on Current
	var apiData struct {
		Current CurrentWeather `json:"current_weather"`
	}

	// Converts body to API Response
	if err = json.NewDecoder(resp.Body).Decode(&apiData); err != nil {
		return
	}

	result = &apiData.Current
	return

}
