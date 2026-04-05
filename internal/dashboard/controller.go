package dashboard

import (
	"github.com/Vivek-Prakash1307/finance/internal/utils"
	"github.com/gin-gonic/gin"
)

var dashboardService *DashboardService

func InitDashboardController(service *DashboardService) {
	dashboardService = service
}

// SUMMARY
func GetSummaryHandler(c *gin.Context) {
	userID := c.GetInt("user_id")

	data, err := dashboardService.GetSummary(userID)
	if err != nil {
		utils.ErrorResponse(c, 500, err.Error())
		return
	}

	utils.SuccessResponse(c, "Summary fetched", data)
}

// CATEGORY
func GetCategoryBreakdownHandler(c *gin.Context) {
	userID := c.GetInt("user_id")

	data, err := dashboardService.GetCategoryBreakdown(userID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

// TRENDS
func GetTrendsHandler(c *gin.Context) {
	userID := c.GetInt("user_id")

	data, err := dashboardService.GetTrends(userID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}



/* package dashboard
import(
	"net/http"
	"github.com/gin-gonic/gin"
)

func GetSummaryHandler(c *gin.Context){
	c.JSON(http.StatusOK,gin.H{
		"message":"Summary route working",
	})
}

func GetCategoryBreakdownHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Category breakdown route working",
	})
}

func GetTrendsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Trends route working",
	})
} */

