package repository

import "database/sql"

type DashboardRepository struct {
	DB *sql.DB
}

// SUMMARY
func (r *DashboardRepository) GetSummary(userID int) (float64, float64, error) {
	var income float64
	var expense float64

	incomeQuery := `
	SELECT COALESCE(SUM(amount), 0)
	FROM financial_records
	WHERE user_id = $1 AND type = 'income'`

	expenseQuery := `
	SELECT COALESCE(SUM(amount), 0)
	FROM financial_records
	WHERE user_id = $1 AND type = 'expense'`

	err := r.DB.QueryRow(incomeQuery, userID).Scan(&income)
	if err != nil {
		return 0, 0, err
	}

	err = r.DB.QueryRow(expenseQuery, userID).Scan(&expense)
	if err != nil {
		return 0, 0, err
	}

	return income, expense, nil
}


func (r *DashboardRepository) GetCategoryBreakdown(userID int) (map[string]float64, error) {
	query := `
	SELECT category, SUM(amount)
	FROM financial_records
	WHERE user_id = $1 AND type = 'expense'
	GROUP BY category`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]float64)

	for rows.Next() {
		var category string
		var total float64
		rows.Scan(&category, &total)
		result[category] = total
	}

	return result, nil
}

type Trend struct {
	Month   string  `json:"month"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

func (r *DashboardRepository) GetTrends(userID int) ([]Trend, error) {
	query := `
	SELECT 
		TO_CHAR(record_date, 'YYYY-MM') as month,
		SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END) as income,
		SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END) as expense
	FROM financial_records
	WHERE user_id = $1
	GROUP BY month
	ORDER BY month`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []Trend

	for rows.Next() {
		var t Trend
		rows.Scan(&t.Month, &t.Income, &t.Expense)
		trends = append(trends, t)
	}

	return trends, nil
}