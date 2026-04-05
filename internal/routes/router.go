package routes

import (
	"github.com/Vivek-Prakash1307/finance/internal/auth"
	"github.com/Vivek-Prakash1307/finance/internal/dashboard"
	"github.com/Vivek-Prakash1307/finance/internal/finance"
	"github.com/Vivek-Prakash1307/finance/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	api := r.Group("/api/v1")

	//auth
	authGroup := api.Group("/auth")
	{
		authGroup.POST("/signup", auth.SignupHandler)
		authGroup.POST("/login", auth.LoginHandler)
	}

	//users
	userGroup := api.Group("/users")
	userGroup.Use(middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"))
	{
		userGroup.GET("", auth.GetUsersHandler)
		userGroup.POST("", auth.CreateUserHandler)
		userGroup.PATCH("/:id", auth.UpdateUserHandler)
	}

	//finance
	recordGroup := api.Group("/records")
	recordGroup.Use(middleware.AuthMiddleware())
	{
		recordGroup.POST("", middleware.RoleMiddleware("admin"), finance.CreateRecordHandler)
		recordGroup.GET("", middleware.RoleMiddleware("admin", "analyst"), finance.GetRecordsHandler)
		recordGroup.PUT("/:id", middleware.RoleMiddleware("admin"), finance.UpdateRecordHandler)
		recordGroup.DELETE("/:id", middleware.RoleMiddleware("admin"), finance.DeleteRecordHandler)
	}

	//dashboard
	dashboardGroup := api.Group("/dashboard")
	dashboardGroup.Use(middleware.AuthMiddleware())
	{
		dashboardGroup.GET("/summary", dashboard.GetSummaryHandler)
		dashboardGroup.GET("/categories", middleware.RoleMiddleware("admin", "analyst"), dashboard.GetCategoryBreakdownHandler)
		dashboardGroup.GET("/trends", middleware.RoleMiddleware("admin", "analyst"), dashboard.GetTrendsHandler)
	}
	return r
}
