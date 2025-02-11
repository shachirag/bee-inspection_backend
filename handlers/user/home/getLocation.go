package homeHandlers

import (
	"bee_inspection/dto/user/home"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
)

type GeocodingResponse struct {
	Results []struct {
		AddressComponents []AddressComponent `json:"address_components"`
	} `json:"results"`
}

type AddressComponent struct {
	LongName  string   `json:"long_name"`
	ShortName string   `json:"short_name"`
	Types     []string `json:"types"`
}

type PlaceDetailsResponse struct {
	AddressComponents []AddressComponent `json:"address_components"`
	Geometry          struct {
		Location struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
	} `json:"geometry"`
}

type ApiResponse struct {
	Result PlaceDetailsResponse `json:"result"`
}

// @Summary Get postalCode
// @Description Fetch postalCode
// @Tags home
// @Description Fetch postalCode
// @Accept application/json
// @Param user body home.GetPostalCodeReqReqDto true "get postalCode"
// @Produce json
// @Success 200 {object} home.GetPostalCodeResDto
// @Router /get-postalCode [get]
func GetLocationByLatLng(c *fiber.Ctx) error {

	var (
		data home.GetPostalCodeReqReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: "Failed to parse request body: " + err.Error(),
		})
	}

	apiKey := os.Getenv("GOOGLE_API_KEY")
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/geocode/json?latlng=%f,%f&key=%s", data.Lat, data.Lng, apiKey)

	response, err := http.Get(apiURL)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: "Error calling Google Geocoding API",
		})
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return c.Status(fiber.StatusNotFound).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: "Error in API response",
		})
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: "Error reading API response",
		})
	}

	var errorResp struct {
		ErrorMessage string `json:"error_message"`
	}
	if err := json.Unmarshal(body, &errorResp); err == nil && errorResp.ErrorMessage != "" {
		return c.Status(fiber.StatusNotFound).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: errorResp.ErrorMessage,
		})
	}

	var apiResp GeocodingResponse
	err = json.Unmarshal(body, &apiResp)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: "Error parsing API response",
		})
	}

	if len(apiResp.Results) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: "No address results found",
		})
	}

	var postalCode string
	for _, component := range apiResp.Results[0].AddressComponents {
		if contains(component.Types, "postal_code") {
			postalCode = component.LongName
			break
		}
	}

	if postalCode == "" {
		return c.Status(fiber.StatusNotFound).JSON(home.GetPostalCodeResDto{
			Status:  false,
			Message: "Postal Code not found",
		})
	}

	fitnessRes := home.GetPostalCodeResDto{
		Status:  true,
		Message: "Data fetched successfully",
		Data: home.PlaceDetailsResDto{
			PinCode: postalCode,
		},
	}

	return c.Status(fiber.StatusOK).JSON(fitnessRes)
}

func contains(slice []string, target string) bool {
	for _, item := range slice {
		if item == target {
			return true
		}
	}
	return false
}
