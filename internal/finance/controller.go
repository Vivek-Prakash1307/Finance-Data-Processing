package finance

import (
	
	"strconv"
	"time"

	"github.com/Vivek-Prakash1307/finance/internal/models"
	"github.com/Vivek-Prakash1307/finance/internal/utils"

	"github.com/gin-gonic/gin"
)

var financeService *FinanceService

func InitFinanceController(service *FinanceService) {
	financeService = service
}

// CREATE
func CreateRecordHandler(c *gin.Context) {
	var req struct {
		Amount   float64 `json:"amount"`
		Type     string  `json:"type"`
		Category string  `json:"category"`
		Date     string  `json:"date"`
		Notes    string  `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request")
		return
	}

	if err := utils.ValidateRecord(req.Amount, req.Type, req.Category); err != nil {
		utils.ErrorResponse(c, 400, err.Error())
		return
	}

	userID := c.GetInt("user_id")

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		utils.ErrorResponse(c, 400, "Invalid date format (YYYY-MM-DD)")
		return
	}

	record := models.FinancialRecord{
		UserID:     userID,
		Amount:     req.Amount,
		Type:       req.Type,
		Category:   req.Category,
		RecordDate: date,
		Notes:      req.Notes,
	}

	err = financeService.CreateRecord(record)
	if err != nil {
		utils.ErrorResponse(c, 500, err.Error())
		return
	}

	utils.SuccessResponse(c, "Record created successfully", nil)
}

// GET (with filters)
func GetRecordsHandler(c *gin.Context) {
	userID := c.GetInt("user_id")

	recordType := c.Query("type")
	category := c.Query("category")

	records, err := financeService.GetRecords(userID, recordType, category)
	if err != nil {
		utils.ErrorResponse(c, 500, err.Error())
		return
	}

	utils.SuccessResponse(c, "Records fetched", records)
}

// UPDATE
func UpdateRecordHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	var req struct {
		Amount   float64 `json:"amount"`
		Category string  `json:"category"`
		Notes    string  `json:"notes"`
	}

	c.BindJSON(&req)

	record := models.FinancialRecord{
		ID:       id,
		UserID:   userID,
		Amount:   req.Amount,
		Category: req.Category,
		Notes:    req.Notes,
	}

	err := financeService.UpdateRecord(record)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Record updated"})
}

// DELETE
func DeleteRecordHandler(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetInt("user_id")

	err := financeService.DeleteRecord(id, userID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Record deleted"})
}