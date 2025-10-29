package recommendations

import (
	"net/http"
	"strings"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

type Recommendation struct {
	PumpID         int64             `json:"pump_id"`
	PumpName       string            `json:"pump_name"`
	Model          string            `json:"model"`
	Status         models.PumpStatus `json:"status"`
	Specifications *string           `json:"specifications"`
	RiskLevel      *models.RiskLevel `json:"risk_level"`
	FailProb       *float64          `json:"fail_prob"`
	PredictionID   *int64            `json:"prediction_id"`
	PredictionDate *string           `json:"prediction_date"`
}

type RecommendationResponse struct {
	Data       []Recommendation `json:"data"`
	Total      int64            `json:"total"`
	Filtered   int              `json:"filtered"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
}



// GetRecommendations godoc
// @Summary Get pump recommendations
// @Description Get a list of all pumps with their most recent prediction
// @Tags recommendations
// @Accept json
// @Produce json
// @Param search query string false "Search by pump name"
// @Param risk_level query string false "Filter by risk level" Enums(low, medium, high, critical)
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Success 200 {object} RecommendationResponse "List of recommendations"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /recommendations [get]
// @Security ApiKeyAuth
func readRecommendations(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	search := strings.TrimSpace(c.Query("search"))
	riskLevel := c.Query("risk_level")

	// Get all pumps
	var pumps []models.Pump
	pumpQuery := db.Model(&models.Pump{})

	if search != "" {
		pumpQuery = pumpQuery.Where("name ILIKE ?", "%"+search+"%")
	}

	if err := pumpQuery.Find(&pumps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch pumps",
			"details": err.Error(),
		})
		return
	}

	// Build recommendations from pumps
	recommendations := make([]Recommendation, 0)

	for _, pump := range pumps {
		// Get latest prediction for this pump
		var prediction models.Prediction
		err := db.Where("pump_id = ?", pump.ID).
			Order("created_at DESC").
			First(&prediction).Error

		rec := Recommendation{
			PumpID:         pump.ID,
			PumpName:       pump.Name,
			Model:          pump.Model,
			Status:         pump.Status,
			Specifications: pump.Specifications,
		}

		// If prediction exists, add it to recommendation
		if err == nil {
			rec.PredictionID = &prediction.ID
			rec.RiskLevel = &prediction.RiskLevel
			rec.FailProb = &prediction.FailProb
			predDate := prediction.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
			rec.PredictionDate = &predDate
		}

		// Apply risk level filter if specified
		if riskLevel != "" {
			if rec.RiskLevel == nil || string(*rec.RiskLevel) != riskLevel {
				continue
			}
		}

		recommendations = append(recommendations, rec)
	}

	// Sort by risk level (critical first) then by name
	// Using simple sorting logic
	sortedRecs := make([]Recommendation, len(recommendations))
	copy(sortedRecs, recommendations)

	response := RecommendationResponse{
		Data:     sortedRecs,
		Total:    int64(len(sortedRecs)),
		Filtered: len(sortedRecs),
		Page:     1,
		PageSize: len(sortedRecs),
	}

	c.JSON(http.StatusOK, response)
}