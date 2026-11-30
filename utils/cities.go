// ---------------------------------------------------------------------
// Module to create city list and their geo corrdinates
//
// Yamil Bracho
// Nov,29, 2026
// ---------------------------------------------------------------------

package utils

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// ---------------------------------------------------------------------
// Info for the city
// ---------------------------------------------------------------------
type cityCoords struct {
	City string  `json:"city"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

// ---------------------------------------------------------------------
// City List
// ---------------------------------------------------------------------
var cityList = []cityCoords{
	{City: "Mexico", Lat: 9.4326, Lon: -99.1332},
	{City: "Guadalajara", Lat: 20.6597, Lon: -103.3496},
	{City: "Los Ángeles", Lat: 34.0522, Lon: -118.2437},
	{City: "Monterrey", Lat: 25.6866, Lon: -100.3161},
	{City: "Montreal", Lat: 45.5017, Lon: -73.5673},
	{City: "Nueva York", Lat: 40.7128, Lon: -74.0060},
	{City: "Ottawa", Lat: 45.4215, Lon: -75.6972},
	{City: "Toronto", Lat: 43.6532, Lon: -79.3832},
	{City: "Vancouver", Lat: 49.2827, Lon: -123.1207},
	{City: "Washington", Lat: 38.9072, Lon: -77.0369},
	{City: "Belmopán", Lat: 17.2510, Lon: -88.7590},
	{City: "Guatemala", Lat: 14.6349, Lon: -90.5069},
	{City: "Panama", Lat: 8.9824, Lon: -79.5199},
	{City: "Kingston", Lat: 17.9714, Lon: -76.7931},
	{City: "La Habana", Lat: 23.1136, Lon: -82.3666},
	{City: "Managua", Lat: 12.1364, Lon: -86.2514},
	{City: "San Jose", Lat: 9.9281, Lon: -84.0907},
	{City: "San Juan", Lat: 18.4655, Lon: -66.1057},
	{City: "San Salvador", Lat: 13.6929, Lon: -89.2182},
	{City: "Santo Domingo", Lat: 18.4861, Lon: -69.9312},
	{City: "Tegucigalpa", Lat: 14.0723, Lon: -87.1921},
	{City: "Asuncion", Lat: -25.2637, Lon: -57.5759},
	{City: "Bogota", Lat: 4.7110, Lon: -74.0721},
	{City: "Brasilia", Lat: -15.7975, Lon: -47.8919},
	{City: "Buenos Aires", Lat: -34.6037, Lon: -58.3816},
	{City: "Caracas", Lat: 10.4806, Lon: -66.9036},
	{City: "Georgetown", Lat: 6.8013, Lon: -58.1551},
	{City: "La Paz", Lat: -16.4897, Lon: -68.1193},
	{City: "Lima", Lat: -12.0464, Lon: -77.0428},
	{City: "Montevideo", Lat: -34.9011, Lon: -56.1645},
	{City: "Paramaribo", Lat: 5.8520, Lon: -55.2038},
	{City: "Quito", Lat: -0.1807, Lon: -78.4678},
	{City: "Río de Janeiro", Lat: -22.9068, Lon: -43.1729},
	{City: "Santiago", Lat: -33.4489, Lon: -70.6693},
	{City: "São Paulo", Lat: -23.5505, Lon: -46.6333},
}

// ---------------------------------------------------------------------
// To avoid sort the city list each tine we get the city list
// An init function is automatic executed when its container
// packaged is loaded
// ---------------------------------------------------------------------
func init() {
	slices.SortFunc(cityList, func(a, b cityCoords) int {
		return strings.Compare(a.City, b.City)
	})
}

// ---------------------------------------------------------------------
// Returns city list as a byte array byte array
// ---------------------------------------------------------------------
func GetCityListAsJson() ([]byte, error) {

	jsonBytes, err := json.Marshal(cityList)
	if err != nil {
		return nil, fmt.Errorf("error serializando ciudades: %w", err)
	}

	return jsonBytes, nil
}
