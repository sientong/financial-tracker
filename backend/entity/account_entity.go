package entity

import "time"

type Account struct {
	ID           string        `gorm:"column:id;primaryKey"`
	UserID       string        `gorm:"column:user_id"`
	AccountName  string        `gorm:"column:type"`
	AccountType  string        `gorm:"column:username"`
	Balance      int64         `gorm:"column:balance"`
	CreatedAt    time.Time     `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time     `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	Transactions []Transaction `gorm:"foreignKey:account_id;references:id"`
}

func (a *Account) TableName() string {
	return "accounts"
}
