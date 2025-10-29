package models

import "time"

// Table ml_models {
//   id integer [pk, increment]
//   model_name varchar(100) [not null]
//   version varchar(50) [not null]
//   bucket_path varchar(500) [not null]
//   model_type model_type_enum [not null]
//   target_pump_models json
//   is_active boolean [default: false]
//   training_date timestamp [not null]
//   training_data_period json
//   performance_metrics json
//   model_size_mb decimal(8,2)
//   inference_time_ms integer
//   created_at timestamp [default: `CURRENT_TIMESTAMP`]
// }

// Enum model_type_enum {
//   anomaly_detection
//   failure_prediction
//   maintenance_scheduling
// }

type PredictionModel struct {
	ID                 int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	PumpID             *int64    `json:"pump_id" gorm:"index;default:null"`
	ModelName          string    `json:"model_name" gorm:"type:varchar(100);not null"`
	BucketPath         string    `json:"bucket_path" gorm:"type:varchar(500);not null"`
	TargetPumpModels   *string   `json:"target_pump_models" gorm:"type:json"`
	TrainingDate       time.Time `json:"training_date" gorm:"not null"`
	PerformanceMetrics *string   `json:"performance_metrics" gorm:"type:json"`
	CreatedAt          time.Time `json:"created_at" gorm:"autoCreateTime"`
}
