package models

import (
    "time"

    "gorm.io/gorm"
)

// Loan represents a loan record for migrations and basic operations.
// type Loan struct {
//     ID        uint           `gorm:"primaryKey" json:"id"`
//     CreatedAt time.Time      `json:"created_at"`
//     UpdatedAt time.Time      `json:"updated_at"`
//     DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

//     // Example domain fields — adjust as needed by your app
//     Borrower string  `json:"borrower" gorm:"size:255;not null"`
//     Amount   float64 `json:"amount" gorm:"type:decimal(10,2);not null"`
//     Status   string  `json:"status" gorm:"size:50;default:'pending'"`
// }
