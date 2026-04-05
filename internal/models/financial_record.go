package models
import (
	"time"
)
type FinancialRecord struct{
	ID			int
	UserID		int 
	Amount		float64
	Type 		string
	Category 	string
	RecordDate	time.Time
	Notes		string
	CreatedAt	time.Time
	UpdatedAt 	time.Time
}

