package repository

import (
	"database/sql"
	"fmt"

	"gdwork/internal/models"
)

// StatsRepository — агрегирующие запросы по таблице expenses.
// Считает суммы сама база (SUM + GROUP BY): база отдаёт готовый отчёт,
// поэтому не нужно выбирать все строки в Go и складывать их вручную.
// Для пользователя это ещё и быстрее: по сети идёт несколько строк ответа,
// а не вся история трат.
type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

// ByCategory — сумма и количество трат по каждой категории за период.
// Пустые from/to означают «без ограничения по дате».
// LEFT JOIN нужен, чтобы траты без категории не выпали из отчёта:
// для них category_id = NULL, а имя берётся из справочника.
func (r *StatsRepository) ByCategory(userID int64, from, to string) ([]models.CategoryStat, error) {
	query := `SELECT COALESCE(e.category_id, 0), COALESCE(c.name, ''),
			COALESCE(SUM(e.amount), 0), COUNT(*)
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`
	args := []any{userID}

	if from != "" {
		query += " AND e.date >= ?"
		args = append(args, from)
	}
	if to != "" {
		query += " AND e.date <= ?"
		args = append(args, to)
	}

	// Порядок — от крупных сумм к мелким: первая категория в легенде сразу
	// самая заметная.
	query += " GROUP BY e.category_id, c.name ORDER BY SUM(e.amount) DESC, e.category_id"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []models.CategoryStat
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.CategoryID, &s.Name, &s.Total, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}

	return stats, rows.Err()
}

// ByMonth — сумма и количество трат по месяцам выбранного года.
// Возвращаются все 12 месяцев: месяцы без трат дополняются нулями, чтобы
// столбцы графика стояли по порядку с января по декабрь, а не «как повезло».
func (r *StatsRepository) ByMonth(userID int64, year int) ([]models.MonthStat, error) {
	rows, err := r.db.Query(
		`SELECT strftime('%Y-%m', e.date), COALESCE(SUM(e.amount), 0), COUNT(*)
		FROM expenses e
		WHERE e.user_id = ? AND e.date >= ? AND e.date <= ?
		GROUP BY strftime('%Y-%m', e.date)
		ORDER BY strftime('%Y-%m', e.date)`,
		userID,
		fmt.Sprintf("%04d-01-01", year),
		fmt.Sprintf("%04d-12-31", year),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	found := make(map[string]models.MonthStat)
	for rows.Next() {
		var s models.MonthStat
		if err := rows.Scan(&s.Month, &s.Total, &s.Count); err != nil {
			return nil, err
		}
		found[s.Month] = s
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	months := make([]models.MonthStat, 0, 12)
	for m := 1; m <= 12; m++ {
		key := fmt.Sprintf("%04d-%02d", year, m)
		stat, ok := found[key]
		if !ok {
			stat = models.MonthStat{Month: key}
		}
		months = append(months, stat)
	}

	return months, nil
}
