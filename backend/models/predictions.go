package models

import "time"

// Table predictions {
//   id integer [pk, increment]
//   pump_id integer [not null, ref: > pumps.id]
//   model_id integer [not null, ref: > ml_models.id]
//   risk_level risk_level_enum [not null]
//   fail_prob float [not null]
//   created_at timestamp [default: `CURRENT_TIMESTAMP`]
// }

// Enum risk_level_enum {
//   low
//   medium
//   high
//   critical
// }

type RiskLevel string

const (
	LowRisk      RiskLevel = "low"
	MediumRisk   RiskLevel = "medium"
	HighRisk     RiskLevel = "high"
	CriticalRisk RiskLevel = "critical"
)

type Prediction struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	PumpID    int64     `json:"pump_id" gorm:"not null;index"`
	ModelID   int64     `json:"model_id" gorm:"not null;index"`
	RiskLevel RiskLevel `json:"risk_level" gorm:"not null"`
	FailProb  float64   `json:"fail_prob" gorm:"not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}
