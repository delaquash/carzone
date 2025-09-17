package models

import (
	"errors" // Provides functions to create and handle errors
	"slices"
	"strconv" // For converting strings to integers
	"strings" // 
	"time" // Used to get the current year

	"github.com/google/uuid"
)

type Car struct {
	ID uuid.UUID `json:"id"`
	Name string	`json:"name"`
	Year string	`json:"year"`
	Brand string `json:"brand"`
	FuelType string `json:"fuel_type"`
	Engine Engine `json:"engine"`
	Price float64 `json:"price"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	
}

type CarRequest struct {
	Name string	`json:"name"`
	Year string	`json:"year"`
	Brand string `json:"brand"`
	FuelType string `json:"fuel_type"`
	Engine Engine `json:"engine"`
	Price float64 `json:"price"`
}

func ValidateRequest(carReq CarRequest) error {
	if err := validateName(carReq.Name); err != nil {
		return err
	}
	if err := validateYear(carReq.Year); err != nil {
		return  err
	}
	if err := validateBrand(carReq.Brand); err != nil {
		return err
	}
	if err := validateEngine(carReq.Engine); err != nil {
		return err
	}
	if err := validateFuelType(carReq.FuelType); err != nil {
		return err
	}
	if err := validatePrice(carReq.Price); err != nil {
		return err
	}
	return nil
}

// validateName checks if the given name is at least 3 characters long
func validateName(name string) error {
	if len(name) < 3 {
		// Return an error if name is empty or too short
		return errors.New("name is required and must be at least 3 characters long")
	}
	// Return nil if name is valid
	return nil
}

// validateYear checks if the given year string is a valid 4-digit year within an acceptable range
func validateYear(year string) error {
	if len(year) != 4 {
		// Return error if the year string does not have exactly 4 characters
		return errors.New("year is required and must be a 4-digit string")
	}

	// Try to convert the year string to an integer
	yearInt, err := strconv.Atoi(year)
	if err != nil {
		// Return error if conversion fails (i.e., the string is not numeric)
		return errors.New("year must be a valid number")
	}

	// Get the current year from the system clock
	currentYear := time.Now().Year()

	// Check if the year is within the valid range (1986 to current year)
	if yearInt < 1986 || yearInt > currentYear {
		return errors.New("year must be between 1986 and the current year")
	}

	// Return nil if year is valid
	return nil
}

func validateBrand(brand string) error {
	if brand == "" {
		return errors.New("brand is required")
	}
	return nil
}

// validateFuelType checks if the given fuelType matches one of the allowed types (case-insensitive)
func validateFuelType(fuelType string) error {
	// Valid fuel types in lowercase
	validFuelTypes := []string{"petrol", "diesel", "electric", "hybrid"}

	// Convert input to lowercase for case-insensitive comparison
	lowerFuelType := strings.ToLower(fuelType)

	// Use slices.Contains to check if the lowercase input exists in the list
	if slices.Contains(validFuelTypes, lowerFuelType) {
		return nil // Valid fuel type
	}

	return errors.New("fuel type must be one of: Petrol, Diesel, Electric, Hybrid")
}

func validateEngine(engine Engine) error {
	if engine.EngineID == uuid.Nil {
		return errors.New(("EngineID is required"))
	}
	if engine.Displacement <= 0 {
		return errors.New(("Displacement must be greater than zero"))
	}
	if engine.NoOfCylinders <= 0 {
		return errors.New("noOfCylinder must be greater than zero")
	}
	if engine.CarRange <= 0 {
		return errors.New("carRange must be greater than zero")
	}
	return nil
}

func validatePrice (price float64) error {
	if price <= 0 {
		return errors.New("Price must be greater than 0")
	}
	return nil
}