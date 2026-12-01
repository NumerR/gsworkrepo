package models

import (
	"fmt"
	"strconv"
	"strings"
)

// CategoryStat — сумма и количество трат по одной категории за период.
// Total хранится в копейках, как и сама трата: в денежных суммах
// накопление float даёт расхождения на копейки.
type CategoryStat struct {
	CategoryID int64
	Name       string
	Total      int64
	Count      int64
}

// Label — подпись категории для легенды графика.
func (s CategoryStat) Label() string {
	if s.Name == "" {
		return "Без категории"
	}
	return s.Name
}

// AmountText — сумма для вывода: "1 234,50 ₽".
func (s CategoryStat) AmountText() string {
	return formatAmount(s.Total)
}

// MonthStat — сумма и количество трат за один месяц выбранного года.
type MonthStat struct {
	Month string // YYYY-MM
	Total int64
	Count int64
}

// monthNames — короткие названия месяцев для подписей на графике.
var monthNames = [...]string{
	"Янв", "Фев", "Мар", "Апр", "Май", "Июн",
	"Июл", "Авг", "Сен", "Окт", "Ноя", "Дек",
}

// Label — название месяца: "Мар".
func (s MonthStat) Label() string {
	n, err := strconv.Atoi(monthNumber(s.Month))
	if err != nil || n < 1 || n > 12 {
		return s.Month
	}
	return monthNames[n-1]
}

// AmountText — сумма для вывода: "1 234,50 ₽".
func (s MonthStat) AmountText() string {
	return formatAmount(s.Total)
}

// monthNumber достаёт номер месяца из строки "YYYY-MM".
func monthNumber(month string) string {
	if len(month) < 7 {
		return ""
	}
	return month[5:7]
}

// formatAmount переводит копейки в строку "1 234,50 ₽" с неразрывным
// пробелом между разрядами: число не «рвётся» при переносе строки.
func formatAmount(kopecks int64) string {
	rub := strconv.FormatInt(kopecks/100, 10)

	var b strings.Builder
	for i, digit := range rub {
		if i > 0 && (len(rub)-i)%3 == 0 {
			b.WriteRune('\u00a0')
		}
		b.WriteRune(digit)
	}

	return fmt.Sprintf("%s,%02d\u00a0₽", b.String(), kopecks%100)
}
