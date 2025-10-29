package models

import "time"

// Table users {
//   id integer [pk, increment]
//   email varchar(100) [not null, unique]
//   clerk_id varchar(100) [not null, unique]
//   role user_role [not null, default: 'viewer']
//   first_name varchar(50)
//   last_name varchar(50)
//   created_at timestamp [default: `CURRENT_TIMESTAMP`]
//   updated_at timestamp [default: `CURRENT_TIMESTAMP`]
//   last_login timestamp
// }

//   Enum user_role {
//     admin
//     operator
//     viewer
//   }

type UserRole string

const (
	AdminRole  UserRole = "admin"
	Operator   UserRole = "operator"
	ViewerRole UserRole = "viewer"
)

type User struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ClerkID   string    `json:"clerk_id" gorm:"type:varchar(100);not null;unique"`
	Email     string    `json:"email" gorm:"type:varchar(100);not null;unique"`
	Role      UserRole  `json:"role" gorm:"not null;default:'viewer'"`
	FirstName string    `json:"first_name" gorm:"type:varchar(50)"`
	LastName  string    `json:"last_name" gorm:"type:varchar(50)"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
	LastLogin time.Time `json:"last_login,omitempty"`
}
