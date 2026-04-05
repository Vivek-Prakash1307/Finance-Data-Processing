package repository

import (
	"database/sql"
	"strconv"

	"github.com/Vivek-Prakash1307/finance/internal/models"
)

type FinancialRepository struct {
	DB *sql.DB
}

// CREATE
func (r *FinancialRepository) CreateRecord(record models.FinancialRecord) error {
	query := `
	INSERT INTO financial_records 
	(user_id, amount, type, category, record_date, notes)
	VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.DB.Exec(query,
		record.UserID,
		record.Amount,
		record.Type,
		record.Category,
		record.RecordDate,
		record.Notes,
	)

	return err
}

// GET (with filters)
func (r *FinancialRepository) GetRecords(userID int, recordType, category string) ([]models.FinancialRecord, error) {
	query := `
	SELECT id, user_id, amount, type, category, record_date, notes
	FROM financial_records
	WHERE user_id = $1`

	args := []interface{}{userID}
	argIndex := 2

	if recordType != "" {
		query += " AND type = $" + strconv.Itoa(argIndex)
		args = append(args, recordType)
		argIndex++
	}

	if category != "" {
		query += " AND category = $" + strconv.Itoa(argIndex)
		args = append(args, category)
	}

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.FinancialRecord

	for rows.Next() {
		var r models.FinancialRecord
		err := rows.Scan(
			&r.ID, &r.UserID, &r.Amount,
			&r.Type, &r.Category,
			&r.RecordDate, &r.Notes,
		)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}

	return records, nil
}

// UPDATE
func (r *FinancialRepository) UpdateRecord(record models.FinancialRecord) error {
	query := `
	UPDATE financial_records
	SET amount = $1, category = $2, notes = $3
	WHERE id = $4 AND user_id = $5`

	_, err := r.DB.Exec(query,
		record.Amount,
		record.Category,
		record.Notes,
		record.ID,
		record.UserID,
	)

	return err
}

// DELETE
func (r *FinancialRepository) DeleteRecord(id int, userID int) error {
	query := `
	DELETE FROM financial_records
	WHERE id = $1 AND user_id = $2`

	_, err := r.DB.Exec(query, id, userID)
	return err
}