package loop

import (
	"backend/models"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"gorm.io/gorm"
)

func PredictLoop(database *gorm.DB) {
	for {
		var pumps []models.Pump
		if err := database.Find(&pumps).Error; err != nil {
			panic("Failed to fetch pumps: " + err.Error())
		}

		var wg sync.WaitGroup
		wg.Add(len(pumps))
		for _, pump := range pumps {
			go func(pump models.Pump) {
				defer wg.Done()
				// call the ML model API to get prediction
				prediction, err := callMLModelAPI(pump)
				if err != nil {
					// handle error (e.g., log it)
					return
				}

				// store the prediction in the database
				if err := storePrediction(database, prediction); err != nil {
					// handle error (e.g., log it)
					return
				}
			}(pump)
		}
		wg.Wait()

		// predict every 30 minutes
		time.Sleep(30 * time.Minute)
	}
}

func storePrediction(db *gorm.DB, prediction models.Prediction) error {
	// Set the timestamp to current time
	prediction.CreatedAt = time.Now()

	// Create the prediction record in the database
	if err := db.Create(&prediction).Error; err != nil {
		return fmt.Errorf("failed to store prediction for pump %d and model %d: %w", prediction.PumpID, prediction.ModelID, err)
	}

	return nil
}

func callMLModelAPI(pump models.Pump) (models.Prediction, error) {
	// fetch from os.Getenv("ML_MODEL_API_URL")/predict-friendly?model=pump.Name
	resp, err := http.Get(os.Getenv("ML_MODEL_API_URL") + "/predict-friendly?model=" + pump.Name)
	if err != nil {
		return models.Prediction{}, err
	}

	defer resp.Body.Close()

	// Check for non-200 status codes
	if resp.StatusCode != http.StatusOK {
		return models.Prediction{}, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	var prediction models.Prediction

	// Decode the response into a map to extract prob_drop
	var apiResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return models.Prediction{}, fmt.Errorf("failed to decode response: %w", err)
	}

	// Extract prob_drop from the nested structure
	predictionData, ok := apiResponse["prediction"].(map[string]interface{})
	if !ok {
		return models.Prediction{}, fmt.Errorf("invalid response structure: missing prediction field")
	}

	probDrop, ok := predictionData["prob_drop"].(float64)
	if !ok {
		return models.Prediction{}, fmt.Errorf("invalid response structure: missing or invalid prob_drop field")
	}

	// Map prob_drop to Prediction fields
	prediction.FailProb = probDrop

	// Determine RiskLevel based on thresholds (adjust these as needed)
	switch {
	case probDrop < 0.2:
		prediction.RiskLevel = "Low"
	case probDrop < 0.5:
		prediction.RiskLevel = "Medium"
	case probDrop < 0.8:
		prediction.RiskLevel = "High"
	default:
		prediction.RiskLevel = "Critical"
	}

	prediction.PumpID = pump.ID
	prediction.ModelID = 1 // TODO

	return prediction, nil
}
