package dashboard

import (
	"fmt"
	"net/http"
	"time"

	"backend/middleware"
	"backend/models"

	"github.com/gin-gonic/gin"
)

type DashboardSummaryItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type DashboardAction struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type DashboardReport struct {
	Name string `json:"name"`
	Date string `json:"date"`
}

type DashboardResponse struct {
	Summary []DashboardSummaryItem `json:"summary"`
	Actions []DashboardAction      `json:"actions"`
	Reports []DashboardReport      `json:"reports"`
	Pumps   []models.Pump          `json:"pumps"`
}

// GetDashboard godoc
// @Summary Get dashboard data
// @Description Get aggregated dashboard data with pre-processed summaries, actions, and reports
// @Tags dashboard
// @Accept json
// @Produce json
// @Success 200 {object} DashboardResponse "Dashboard data"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /dashboard [get]
// @Security ApiKeyAuth
func readDashboard(c *gin.Context) {
	db, dbErr := middleware.GetDBFromContext(c)
	if dbErr != nil {
		c.JSON(http.StatusInternalServerError, dbErr)
		return
	}

	var response DashboardResponse

	var activePumpsCount int64
	db.Model(&models.Pump{}).Where("status = ?", "active").Count(&activePumpsCount)

	var availablePumpsCount int64
	db.Model(&models.Pump{}).Where("status = ?", "inactive").Count(&availablePumpsCount)

	var maintenancePumpsCount int64
	db.Model(&models.Pump{}).Where("status IN (?)", []string{"maintenance", "fault"}).Count(&maintenancePumpsCount)

	weekFromNow := time.Now().AddDate(0, 0, 7)
	var weeklyFailuresCount int64
	db.Model(&models.Prediction{}).Where(
		"created_at <= ? AND risk_level IN (?)",
		weekFromNow,
		[]string{"high", "critical"},
	).Count(&weeklyFailuresCount)

	response.Summary = []DashboardSummaryItem{
		{
			Value: fmt.Sprintf("%d", activePumpsCount),
			Label: "Bombas ativas",
		},
		{
			Value: fmt.Sprintf("%d", availablePumpsCount),
			Label: "Bombas disponíveis",
		},
		{
			Value: fmt.Sprintf("%d", maintenancePumpsCount),
			Label: "Bombas em manutenção/falha",
		},
		{
			Value: fmt.Sprintf("%d", weeklyFailuresCount),
			Label: "Falhas previstas para essa semana",
		},
	}

	var alerts []models.Alert
	if err := db.Limit(5).Order("created_at DESC").Find(&alerts).Error; err == nil {
		actions := make([]DashboardAction, len(alerts))
		for i, alert := range alerts {
			actionType := "warning"
			if alert.Severity == models.Critical || alert.Severity == models.Error {
				actionType = "danger"
			} else if alert.Severity == models.Info {
				actionType = "info"
			}

			actions[i] = DashboardAction{
				Type: actionType,
				Text: alert.Message,
			}
		}
		response.Actions = actions
	} else {
		response.Actions = []DashboardAction{
			{Type: "info", Text: "Nenhum alerta recente encontrado."},
		}
	}

	// TODO: Add reports logic when maintenance schedules are implemented
	response.Reports = []DashboardReport{
		{Name: "Nenhum relatório disponível", Date: "-"},
	}

	var pumps []models.Pump
	if err := db.Find(&pumps).Error; err != nil {
		pumps = []models.Pump{}
	}

	response.Pumps = pumps

	c.JSON(http.StatusOK, response)
}