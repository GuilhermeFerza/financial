package models

import "time"

type Usuario struct {
	ID          int       `json:"id" gorm:"column:id;primaryKey"`
	Name        string    `json:"name" gorm:"column:name"`
	Email       string    `json:"email" gorm:"column:email"`
	AccountType string    `json:"accountType" gorm:"column:account_type"`
	CreatedAt   time.Time `json:"createdAt" gorm:"column:created_at;autoCreateTime"`
}

func (Usuario) TableName() string {
	return "users"
}

type Transacao struct {
	ID              int       `json:"id" gorm:"column:id;primaryKey"`
	UserID          int       `json:"userId" gorm:"column:userId"`
	CategoryID      int       `json:"categoryId" gorm:"column:categoryId"`
	Value           float64   `json:"value" gorm:"column:value"`
	TransactionDate time.Time `json:"transactionDate" gorm:"column:transactionDate"`
	Status          string    `json:"status" gorm:"column:status"`
}

func (Transacao) TableName() string {
	return "transactions"
}

type Imposto struct {
	ID             int       `json:"id" gorm:"column:id;primaryKey"`
	UserID         int       `json:"userId" gorm:"column:userId"`
	TaxesName      string    `json:"taxesName" gorm:"column:taxesName"`
	EstimatedValue float64   `json:"estimatedValue" gorm:"column:estimatedValue"`
	DueDate        time.Time `json:"dueDate" gorm:"column:dueDate"`
	AlertDay       int       `json:"alertDay" gorm:"column:alertDay"`
	PaymentStatus  string    `json:"paymentStatus" gorm:"column:paymentStatus"`
}

func (Imposto) TableName() string {
	return "taxes"
}
