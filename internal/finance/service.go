package finance

import (
	"github.com/Vivek-Prakash1307/finance/internal/models"
	"github.com/Vivek-Prakash1307/finance/internal/repository"
)

type FinanceService struct {
	Repo *repository.FinancialRepository
}

// CREATE
func (s *FinanceService) CreateRecord(record models.FinancialRecord) error {
	return s.Repo.CreateRecord(record)
}

// GET
func (s *FinanceService) GetRecords(userID int, recordType, category string) ([]models.FinancialRecord, error) {
	return s.Repo.GetRecords(userID, recordType, category)
}

// UPDATE
func (s *FinanceService) UpdateRecord(record models.FinancialRecord) error {
	return s.Repo.UpdateRecord(record)
}

// DELETE
func (s *FinanceService) DeleteRecord(id int, userID int) error {
	return s.Repo.DeleteRecord(id, userID)
}