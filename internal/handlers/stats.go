package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"gdwork/internal/repository"
)

// statsView — параметры страницы статистики: период для круговой диаграммы
// и год для столбчатой. Это две независимые оси: категории смотрят за
// произвольный отрезок, месяцы — за один календарный год.
type statsView struct {
	From string // YYYY-MM-DD, пусто — без ограничения
	To   string
	Year int
}

// Years — список годов для выпадающего списка: текущий и пять предыдущих.
// Если выбран год вне списка, он добавляется — иначе фильтр «потерялся».
func (v statsView) Years() []int {
	current := time.Now().Year()

	years := make([]int, 0, 7)
	for y := current; y >= current-5; y-- {
		years = append(years, y)
	}
	for _, y := range years {
		if y == v.Year {
			return years
		}
	}
	return append([]int{v.Year}, years...)
}

// parseStatsFilter читает ?from=2026-01-01&to=2026-12-31&year=2026.
// Битое значение молча заменяется значением по умолчанию: статистика —
// справочная страница, и ошибочная ссылка не должна показывать ошибку.
func parseStatsFilter(r *http.Request) statsView {
	query := r.URL.Query()

	view := statsView{
		From: normalizeDate(query.Get("from")),
		To:   normalizeDate(query.Get("to")),
		Year: time.Now().Year(),
	}
	if year, err := strconv.Atoi(query.Get("year")); err == nil && year >= 1970 && year <= 2100 {
		view.Year = year
	}

	return view
}

// categoryStatJSON и monthStatJSON — формат JSON-ответа.
// Суммы в копейках (целые числа): в JSON нет типа «копейки», а float
// в деньгах со временем даёт расхождения.
type categoryStatJSON struct {
	CategoryID int64  `json:"category_id"`
	Name       string `json:"name"`
	Total      int64  `json:"total"`
	Count      int64  `json:"count"`
}

type monthStatJSON struct {
	Month string `json:"month"`
	Total int64  `json:"total"`
	Count int64  `json:"count"`
}

// StatsByCategory — JSON-эндпоинт для круговой диаграммы.
// Отдаёт данные только текущего пользователя: user_id берётся из сессии,
// а не из запроса, поэтому чужие суммы получить нельзя.
func StatsByCategory(repo *repository.StatsRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := parseStatsFilter(r)

		items, err := repo.ByCategory(currentUser(r).ID, filter.From, filter.To)
		if err != nil {
			serverError(w, err)
			return
		}

		var total int64
		for _, item := range items {
			total += item.Total
		}

		payload := make([]categoryStatJSON, 0, len(items))
		for _, item := range items {
			payload = append(payload, categoryStatJSON{
				CategoryID: item.CategoryID,
				Name:       item.Label(),
				Total:      item.Total,
				Count:      item.Count,
			})
		}

		writeJSON(w, map[string]any{
			"from":  filter.From,
			"to":    filter.To,
			"total": total,
			"items": payload,
		})
	}
}

// StatsByMonth — JSON-эндпоинт для столбчатой диаграммы.
func StatsByMonth(repo *repository.StatsRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := parseStatsFilter(r)

		items, err := repo.ByMonth(currentUser(r).ID, filter.Year)
		if err != nil {
			serverError(w, err)
			return
		}

		var total int64
		for _, item := range items {
			total += item.Total
		}

		payload := make([]monthStatJSON, 0, len(items))
		for _, item := range items {
			payload = append(payload, monthStatJSON{
				Month: item.Month,
				Total: item.Total,
				Count: item.Count,
			})
		}

		writeJSON(w, map[string]any{
			"year":  filter.Year,
			"total": total,
			"items": payload,
		})
	}
}

// StatsPage — страница «Статистика» с двумя графиками.
// Сами данные подгружает JavaScript через fetch с JSON-эндпоинтов:
// страница отдаётся сразу, графики рисуются по данным из базы.
func StatsPage(templates *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := parseStatsFilter(r)

		render(w, r, templates, map[string]any{
			"Title": "Статистика",
			"Stats": filter,
		})
	}
}

// writeJSON отдаёт ответ в JSON. Content-Type ставится до записи тела:
// иначе Go успевает отдать text/plain, и браузер разбирает ответ не как JSON.
func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	noStore(w)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Println("JSON error:", err)
	}
}
