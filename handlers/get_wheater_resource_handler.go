// ---------------------------------------------------------------------
// Module Get Weather Resource Handler
//
// Yamil Bracho
// Nov,29, 2026
// ---------------------------------------------------------------------

package handlers

import (
	"context"
	"mcp-weather-go/utils"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// -----------------------------------------------------------------
// Implements handler
// return pointer to ReadResourceResult or error
// -----------------------------------------------------------------
func GetWeatherCityListResourceHandler(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	cityData, err := utils.GetCityListAsJson()
	if err != nil {
		return nil, err
	}

	return &mcp.ReadResourceResult{
		Contents: []*mcp.ResourceContents{
			{
				URI:      req.Params.URI,
				MIMEType: "application/json",
				Text:     string(cityData),
			},
		},
	}, nil
}