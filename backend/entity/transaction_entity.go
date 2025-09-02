package entity

import "time"

type Transaction struct {
	ID              string    `gorm:"column:id;primaryKey"`
	AccountID       string    `gorm:"column:account_id"`
	Amount          int64     `gorm:"column:amount"`
	TransactionDate time.Time `gorm:"column:transaction_date"`
	Description     string    `gorm:"column:description"`
	TransactionType string    `gorm:"column:transaction_type"` // e.g., "credit" or "debit"
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
}

func (t *Transaction) TableName() string {
	return "transactions"
}
