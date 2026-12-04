// ---------------------------------------------------------------------
// Module Get Weather Tool Handler
//
// Yamil Bracho
// Nov,29, 2026
// ---------------------------------------------------------------------

package handlers

import (
	"context"
	"fmt"
	"log"

	"mcp-weather-go/utils"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)


// -----------------------------------------------------------------
// Input Parameters for this tool
// -----------------------------------------------------------------
type WeatherInput struct {
	City      string  `json:"city" jsonschema:"City Name (ex. Panama, Madrid, Bogota)"`
	Latitude  float64 `json:"latitude" jsonschema:"Geo Latitude (ex. 8.9824)"`
	Longitude float64 `json:"longitude" jsonschema:"Geo Longitude (ex. -79.5199)"`
}

// -----------------------------------------------------------------
// Implements handler
// return pointer to CallToolResult or error
// -----------------------------------------------------------------
func GetWeatherToolHandler(ctx context.Context, req *mcp.CallToolRequest, input WeatherInput) (*mcp.CallToolResult, any, error) {

	log.Printf("[INFO] Checking weather for %s (lat: %.4f, lon: %.4f)", input.City, input.Latitude, input.Longitude)
	
	currentWeather, err := utils.GetWheather(ctx, input.Latitude, input.Longitude)
	if err != nil {
		log.Printf("[ERROR] OPEN-METEO API Failure Call for %s: %v", input.City, err)
		return nil, nil, fmt.Errorf("Error gegetting data from OPEN-METEO API: %w", err)
	}

	result := fmt.Sprintf(
		"Weather in %s (%.2f, %.2f):\n- Temperature: %.1f °C\n- WindSpeed: %.1f km/h\n- Time: %s UTC",
		input.City, input.Latitude, input.Longitude,
		currentWeather.Temperature, currentWeather.WindSpeed, currentWeather.Time,
	)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: result},
		},
	}, nil, nil

}
