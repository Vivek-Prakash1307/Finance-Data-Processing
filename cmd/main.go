package main

import (
	"github.com/Vivek-Prakash1307/finance/internal/config"
	"github.com/Vivek-Prakash1307/finance/internal/db"
	"github.com/Vivek-Prakash1307/finance/internal/routes"
	"github.com/Vivek-Prakash1307/finance/internal/auth"
	"github.com/Vivek-Prakash1307/finance/internal/repository"
	"github.com/Vivek-Prakash1307/finance/internal/finance"
	"github.com/Vivek-Prakash1307/finance/internal/dashboard"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
)
	
func main(){

	err:=godotenv.Load()
	if err!=nil{
		log.Println("No .env file found. using os environment variables")
	}
	 
	// loding the config
	cfg:=config.LoadConfig()
	fmt.Println("DB URL:", cfg.DBUrl)

	// connecting to the database
	database :=db.ConnectDatabase(cfg.DBUrl)


	//Run migrations
	db.RunMigrations(database)

	userRepo := &repository.UserRepository{DB: database}
	sessionRepo := &repository.SessionRepository{DB: database}

	authService := &auth.AuthService{
		UserRepo:    userRepo,
		SessionRepo: sessionRepo,
	}

	auth.InitAuthController(authService)
	
	financeRepo := &repository.FinancialRepository{DB: database}

	financeService := &finance.FinanceService{
		Repo: financeRepo,
	}

	finance.InitFinanceController(financeService)

	dashboardRepo := &repository.DashboardRepository{DB: database}

	dashboardService := &dashboard.DashboardService{
		Repo: dashboardRepo,
	}

	dashboard.InitDashboardController(dashboardService)

	r := routes.SetupRouter()
	// r.Run(":8080")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}