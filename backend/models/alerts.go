package models

import "time"

// Table alerts {
//   id integer [pk, increment]
//   pump_id integer [not null, ref: > pumps.id]
//   prediction_id integer [ref: > predictions.id]
//   alert_type alert_type_enum [not null]
//   severity severity_enum [not null]
//   title varchar(200) [not null]
//   message text [not null]
//   alert_data json
//   is_read boolean [default: false]
//   created_at timestamp [default: `CURRENT_TIMESTAMP`]
// }

// Enum alert_type_enum {
//   failure
//   anomaly
//   threshold_exceeded
//   sensor_offline
// }

// Enum severity_enum {
//   info
//   warning
//   error
//   critical
// }

type AlertType string

const (
	Failure           AlertType = "failure"
	Anomaly           AlertType = "anomaly"
	ThresholdExceeded AlertType = "threshold_exceeded"
	SensorOffline     AlertType = "sensor_offline"
)

type Severity string

const (
	Info     Severity = "info"
	Warning  Severity = "warning"
	Error    Severity = "error"
	Critical Severity = "critical"
)

type Alert struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	PumpID       int64     `json:"pump_id" gorm:"not null;index"`
	PredictionID int64     `json:"prediction_id" gorm:"index"`
	AlertType    AlertType `json:"alert_type" gorm:"not null"`
	Severity     Severity  `json:"severity" gorm:"not null"`
	Title        string    `json:"title" gorm:"type:varchar(200);not null"`
	Message      string    `json:"message" gorm:"type:text;not null"`
	AlertData    *string   `json:"alert_data" gorm:"type:json"`
	IsRead       bool      `json:"is_read" gorm:"default:false"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
}
