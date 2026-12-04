// ---------------------------------------------------------------------
// Module Get Weather Prompt Handler
//
// Yamil Bracho
// Nov,29, 2026
// ---------------------------------------------------------------------

package handlers

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// -----------------------------------------------------------------
// Implements handler
// return pointer to GetPromptResult or error
// -----------------------------------------------------------------
func GetWeatherPromptHandler(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {

	city := strings.TrimSpace(req.Params.Arguments["city"])
	if city == "" {
		city = "Panama"
	}
	log.Printf("[INFO] prompt city %s.", city)

	instruccions := fmt.Sprintf(
		"You want to know abour weather in %s. "+
		"Determine the approximate latitude and longitude of %s, call the 'get_weather' tool with that data,"+
		"and then present a user-friendly summary.",
		city, city,
	)

	return &mcp.GetPromptResult{
		Description: "Prompt to check a city's weather",
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{
					Text: instruccions,
				},
			},
		},
	}, nil

}
