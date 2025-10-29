package models

import "time"

// Table pumps {
//   id integer [pk, increment]
//   pump_code varchar(50) [not null, unique]
//   name varchar(100) [not null]
//   coordinates point
//   model varchar(100)
//   serial_number varchar(100)
//   installation_date date
//   maintenance_interval_days integer [default: 90]
//   status pump_status [default: 'active']
//   specifications json
//   created_at timestamp [default: `CURRENT_TIMESTAMP`]
//   updated_at timestamp [default: `CURRENT_TIMESTAMP`]
// }

// Enum pump_status {
//   active
//   maintenance
//   inactive
//   fault
// }

type PumpStatus string

const (
	Active      PumpStatus = "active"
	Maintenance PumpStatus = "maintenance"
	Inactive    PumpStatus = "inactive"
	Fault       PumpStatus = "fault"
)

type Pump struct {
	ID               int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name             string     `json:"name" gorm:"type:varchar(100);not null"`
	Coordinates      *Point     `json:"coordinates" gorm:"type:point"`
	Model            string     `json:"model" gorm:"type:varchar(100)"`
	SerialNumber     string     `json:"serial_number" gorm:"type:varchar(100)"`
	InstallationDate time.Time  `json:"installation_date" gorm:"type:date"`
	Status           PumpStatus `json:"status" gorm:"default:'active'"`
	Specifications   *string    `json:"specifications" gorm:"type:json"`
	CreatedAt        time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}
