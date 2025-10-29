package database

import (
	"backend/models"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"gorm.io/gorm"
)

func PopulatePumps(db *gorm.DB) error {
	pumpTemplates := []struct {
		Name           string
		Coordinates    models.Point
		Model          string
		SerialNumber   string
		Status         models.PumpStatus
		Specifications map[string]any
	}{
		{
			Name:         "Bomba de Água",
			Coordinates:  models.Point{X: -46.6918, Y: -23.5975}, // São Paulo - Vila Olímpia
			Model:        "693",
			SerialNumber: "GR2024001234",
			Status:       models.Active,
			Specifications: map[string]any{
				"flow_rate_lpm":    180.0,
				"max_pressure_bar": 40.0,
				"power_rating_kw":  7.5,
				"efficiency_pct":   88.5,
				"inlet_size_mm":    80,
				"outlet_size_mm":   65,
				"weight_kg":       45.2,
			},
		},
	}

	var pumps []models.Pump
	now := time.Now()

	for _, template := range pumpTemplates {
		specsJSON, _ := json.Marshal(template.Specifications)
		specsStr := string(specsJSON)

		pump := models.Pump{
			Name:             template.Name,
			Coordinates:      &template.Coordinates,
			Model:            template.Model,
			SerialNumber:     template.SerialNumber,
			InstallationDate: now.Add(-time.Duration(rand.Intn(1095)+30) * 24 * time.Hour),
			Status:           template.Status,
			Specifications:   &specsStr,
			CreatedAt:        now.Add(-time.Duration(rand.Intn(1095)+30) * 24 * time.Hour),
		}

		pumps = append(pumps, pump)
	}

	if err := db.CreateInBatches(pumps, 10).Error; err != nil {
		return fmt.Errorf("failed to create pumps: %v", err)
	}

	fmt.Printf("Successfully created %d pumps\n", len(pumps))
	return nil
}

func PopulateAll(db *gorm.DB) error {
	fmt.Println("Starting database population...")

	if err := PopulatePumps(db); err != nil {
		return fmt.Errorf("failed to populate pumps: %v", err)
	}

	fmt.Println("Database population completed successfully!")

	var pumpCount int64
	db.Model(&models.Pump{}).Count(&pumpCount)

	fmt.Printf("Summary:\n")
	fmt.Printf("- Pumps: %d\n", pumpCount)

	return nil
}
