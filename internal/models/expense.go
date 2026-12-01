package models

import (
	"fmt"
	"time"
)

type Expense struct {
	ID           int64
	UserID       int64 // владелец траты: список всегда отфильтрован по нему
	Amount       int64 // в копейках
	Description  string
	Date         string // YYYY-MM-DD
	CategoryID   int64  // 0 — категория не выбрана
	CategoryName string // приходит из JOIN с categories
}

// CategoryText — название категории для отображения.
func (e Expense) CategoryText() string {
	if e.CategoryName == "" {
		return "Без категории"
	}
	return e.CategoryName
}

// AmountInput — сумма для поля формы: "1234.50".
func (e Expense) AmountInput() string {
	if e.Amount == 0 {
		return ""
	}
	return fmt.Sprintf("%d.%02d", e.Amount/100, e.Amount%100)
}

// AmountText — сумма для отображения: "1 234,50 ₽".
func (e Expense) AmountText() string {
	return formatAmount(e.Amount)
}

// DateText — дата для отображения: "24.10.2026".
func (e Expense) DateText() string {
	t, err := time.Parse(time.DateOnly, e.Date)
	if err != nil {
		return e.Date
	}
	return t.Format("02.01.2006")
}
