package main

import (
	"backend/constants"
	"backend/database"
	"backend/loop"
	"backend/middleware"
	"backend/routes"
	"backend/utils"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "backend/docs"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// @title Pump Management API
// @version 1.0
// @description API for managing industrial pumps, sensors, maintenance schedules, predictions and alerts
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	var healthCheck = flag.String("health-check", "", "Run health check on the server")
	flag.Parse()

	if *healthCheck != "" {
		if err := runHealthCheck(*healthCheck); err != nil {
			fmt.Printf("Health check failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Health check passed")
		os.Exit(0)
	} else {
		runServer()
	}
}

func runHealthCheck(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned non-200 status code: %d", resp.StatusCode)
	}

	return nil
}

func runServer() {
	if os.Getenv("GIN_MODE") == "release" {
		gin.DisableConsoleColor()
		log.Println("Starting backend server in RELEASE mode.")
		log.Printf("Backend server running on 0.0.0.0:%s\n", constants.BackendPort)
	} else {
		godotenv.Load("../.env")
		log.Println("Starting backend server in DEVELOPMENT mode.")
	}

	utils.InitClerk()
	jwksClient := utils.NewJWKSClient()

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	go loop.PredictLoop(db)

	if os.Getenv("GIN_MODE") == "release" {
		gin.DisableConsoleColor()
	}

	router := routes.SetupRouter(middleware.DBContextMiddleware(db), jwksClient)

	router.Run(fmt.Sprintf(":%s", constants.BackendPort))
}
