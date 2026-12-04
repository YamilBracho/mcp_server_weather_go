// ---------------------------------------------------------------------
// MCP Weather Server
//
// Yamil Bracho
// Nov,29, 2026
// Cambio para probar
// ---------------------------------------------------------------------

package main

import (
	"context"
	"log"
	"mcp-weather-go/handlers"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {

	// -----------------------------------------------------------------
	// Create MCP server instance
	// -----------------------------------------------------------------
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mcp-weather-server",
		Version: "1.0.0",
	}, nil)


	// -----------------------------------------------------------------
	// functions to make actions, calculations, third party API calls
	// The LLM decides when call them according the context  
	// -----------------------------------------------------------------
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "get_weather",
			Description: "Returns temperature, WindSpeed in the given coordinates (or city).",
		},
		handlers.GetWeatherToolHandler)

	// -----------------------------------------------------------------
	// Registers a predefined PROMPT to allow the user easily to invoke
	// the tool
	// -----------------------------------------------------------------
	server.AddPrompt(&mcp.Prompt{
		Name:        "get_city",
		Description: "Returns America cities list with their geolocation coordinates.",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "city",
				Description: "City Name (ex. Panama, Caracas, Mexico)",
				Required:    true,
			},
		},
	}, handlers.GetWeatherPromptHandler)

	// -----------------------------------------------------------------
	// Registers resource
	// Read-only datasource indetified by a fixed URI 
	// (Ex: lima://alertas/panama)
	// Useful to show a list of available values
	// -----------------------------------------------------------------
	server.AddResource(&mcp.Resource{
		URI:         "weather://cities",
		Name:        "city",
		Title:       "City and its coordinates List",
		Description: "List of cities and its coordinates (latitude and longitud)",
		MIMEType:    "application/json",
	}, handlers.GetWeatherCityListResourceHandler)

	// -----------------------------------------------------------------
	// Start server in (stdio)
	// -----------------------------------------------------------------
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Error running MCP Server: %v", err)
	}

}
