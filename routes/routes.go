package routes

import (
	"bioskop-backend/handlers"
	"bioskop-backend/middleware"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Custom recovery: log panic tapi tetap jalan
	r.Use(func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("[PANIC] %s\n", r)
				fmt.Printf("[PANIC] Stack: %s\n", debug.Stack())
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
				})
			}
		}()
		c.Next()
	})

	r.Use(gin.Logger())

	// ==================== PUBLIC ====================
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Bioskop API berjalan",
		})
	})

	// ==================== PROTECTED ====================
	api := r.Group("/api")

	authHandler := handlers.NewAuthHandler()
	api.POST("/login", authHandler.Login)

	api.Use(middleware.AuthMiddleware())
	{
		// Schedule
		scheduleHandler := handlers.NewScheduleHandler()
		api.POST("/schedules/preview", scheduleHandler.PreviewSchedule)
		api.POST("/schedules", scheduleHandler.CreateSchedules)
		api.PUT("/schedules/:id", scheduleHandler.UpdateSchedule)
		api.DELETE("/schedules/:id", scheduleHandler.DeleteSchedule)
	}

	return r
}
