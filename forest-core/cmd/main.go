package main

import (
	"fmt"
	"log"
	"os"

	"forest-core/config"
	"forest-core/internal/handler"
	"forest-core/internal/middleware"
	"forest-core/internal/model"
	"forest-core/internal/repository"
	"forest-core/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	db.AutoMigrate(&model.TreeRecord{}, &model.DroneLog{}, &model.User{}, &model.Ranger{}, &model.DispatchOrder{})

	os.MkdirAll("uploads", 0755)

	gin.SetMode(cfg.Server.Mode)
	router := gin.Default()

	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggerMiddleware(logger))

	router.Static("/uploads", "./uploads")

	treeRecordRepo := repository.NewTreeRecordRepository(db)
	rangerRepo := repository.NewRangerRepository(db)
	dispatchOrderRepo := repository.NewDispatchOrderRepository(db)

	smsService := service.NewSMSService()
	treeRecordService := service.NewTreeRecordService(treeRecordRepo)
	dispatchService := service.NewDispatchService(rangerRepo, dispatchOrderRepo, treeRecordRepo, smsService)

	treeRecordHandler := handler.NewTreeRecordHandler(treeRecordService)
	dispatchHandler := handler.NewDispatchHandler(dispatchService)
	wsHandler := handler.NewWebSocketHandler()

	v1 := router.Group("/api/v1")
	{
		trees := v1.Group("/trees")
		{
			trees.GET("", treeRecordHandler.GetTreeRecords)
			trees.GET("/all", treeRecordHandler.GetAllTreeRecords)
			trees.GET("/:id", treeRecordHandler.GetTreeRecord)
			trees.POST("", treeRecordHandler.CreateTreeRecord)
			trees.PUT("/:id", treeRecordHandler.UpdateTreeRecord)
			trees.DELETE("/:id", treeRecordHandler.DeleteTreeRecord)
		}

		v1.GET("/trees/realtime", wsHandler.HandleConnection)

		v1.POST("/upload", treeRecordHandler.UploadFromDrone)

		stats := v1.Group("/stats")
		{
			stats.GET("/overview", treeRecordHandler.GetStatsOverview)
			stats.GET("/trend", treeRecordHandler.GetTrendData)
		}

		dispatch := v1.Group("/dispatch")
		{
			dispatch.POST("", dispatchHandler.DispatchToRanger)
			dispatch.GET("/rangers", dispatchHandler.GetAllRangers)
			dispatch.GET("/rangers/nearby", dispatchHandler.GetRangersNearby)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
			"clients": service.GetHub().ClientCount(),
		})
	})

	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	logger.Info("Server starting", zap.String("addr", addr))
	router.Run(addr)
}
