package dashboard

import "github.com/Vivek-Prakash1307/finance/internal/repository"

type DashboardService struct {
	Repo *repository.DashboardRepository
}

// SUMMARY
func (s *DashboardService) GetSummary(userID int) (map[string]float64, error) {
	income, expense, err := s.Repo.GetSummary(userID)
	if err != nil {
		return nil, err
	}

	return map[string]float64{
		"total_income":  income,
		"total_expense": expense,
		"net_balance":   income - expense,
	}, nil
}

// CATEGORY
func (s *DashboardService) GetCategoryBreakdown(userID int) (map[string]float64, error) {
	return s.Repo.GetCategoryBreakdown(userID)
}

// TRENDS
func (s *DashboardService) GetTrends(userID int) ([]repository.Trend, error) {
	return s.Repo.GetTrends(userID)
}