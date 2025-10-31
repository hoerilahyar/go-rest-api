package handlers

import (
	"net/http"
	"os"
	"runtime"
	"time"

	"go-rest-api/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

type HealthHandler struct {
	startTime time.Time
	db        interface{} // database connection
}

type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp string                 `json:"timestamp"`
	Uptime    string                 `json:"uptime"`
	Version   string                 `json:"version"`
	System    SystemInfo             `json:"system"`
	Database  DatabaseInfo           `json:"database"`
	Services  map[string]ServiceInfo `json:"services"`
}

type SystemInfo struct {
	GoVersion    string  `json:"go_version"`
	OS           string  `json:"os"`
	Architecture string  `json:"architecture"`
	CPUUsage     float64 `json:"cpu_usage,omitempty"`
	MemoryUsage  float64 `json:"memory_usage,omitempty"`
	Goroutines   int     `json:"goroutines"`
}

type DatabaseInfo struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type ServiceInfo struct {
	Status  string `json:"status"`
	Latency string `json:"latency,omitempty"`
	Error   string `json:"error,omitempty"`
}

func NewHealthHandler(db interface{}) *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
		db:        db,
	}
}

// HealthCheck returns comprehensive server status
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	health := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
		Uptime:    time.Since(h.startTime).String(),
		Version:   "1.0.0",
		System:    h.getSystemInfo(),
		Database:  h.checkDatabase(),
		Services:  h.checkServices(),
	}

	// Jika ada service yang down, set status ke unhealthy
	for _, service := range health.Services {
		if service.Status == "down" {
			health.Status = "unhealthy"
			break
		}
	}

	if health.Database.Status == "down" {
		health.Status = "unhealthy"
	}

	response.Success(c, "Health check completed", health)
}

// SimpleHealth returns basic health status
func (h *HealthHandler) SimpleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Format(time.RFC3339),
		"uptime":    time.Since(h.startTime).String(),
	})
}

func (h *HealthHandler) getSystemInfo() SystemInfo {
	info := SystemInfo{
		GoVersion:    runtime.Version(),
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		Goroutines:   runtime.NumGoroutine(),
	}

	// Get CPU usage
	if cpuPercent, err := cpu.Percent(time.Second, false); err == nil && len(cpuPercent) > 0 {
		info.CPUUsage = cpuPercent[0]
	}

	// Get Memory usage
	if memInfo, err := mem.VirtualMemory(); err == nil {
		info.MemoryUsage = memInfo.UsedPercent
	}

	return info
}

func (h *HealthHandler) checkDatabase() DatabaseInfo {
	if h.db == nil {
		return DatabaseInfo{
			Status:  "down",
			Message: "Database connection not available",
		}
	}

	// Untuk MySQL database
	if db, ok := h.db.(interface {
		Ping() error
	}); ok {
		// start := time.Now()
		err := db.Ping()
		// _ := time.Since(start).String()

		if err != nil {
			return DatabaseInfo{
				Status:  "down",
				Message: err.Error(),
			}
		}

		return DatabaseInfo{
			Status:  "up",
			Message: "Connected to MySQL database",
		}
	}

	return DatabaseInfo{
		Status:  "unknown",
		Message: "Unknown database type",
	}
}

func (h *HealthHandler) checkServices() map[string]ServiceInfo {
	services := make(map[string]ServiceInfo)

	// Check external services (contoh)
	services["redis"] = h.checkRedis()
	services["external_api"] = h.checkExternalAPI()
	services["file_system"] = h.checkFileSystem()

	return services
}

func (h *HealthHandler) checkRedis() ServiceInfo {
	// Implementasi check Redis connection
	// Untuk sekarang kita return mock
	return ServiceInfo{
		Status: "up",
		// Latency: "2ms", // Uncomment jika implementasi real
	}
}

func (h *HealthHandler) checkExternalAPI() ServiceInfo {
	// Check connection to external API
	// Contoh: check Google
	start := time.Now()
	_, err := http.Get("https://www.google.com")
	latency := time.Since(start)

	if err != nil {
		return ServiceInfo{
			Status: "down",
			Error:  err.Error(),
		}
	}

	return ServiceInfo{
		Status:  "up",
		Latency: latency.String(),
	}
}

func (h *HealthHandler) checkFileSystem() ServiceInfo {
	// Check disk space atau file system access
	// Contoh sederhana: check if we can write to temp directory
	tempFile := "temp_health_check.txt"
	err := os.WriteFile(tempFile, []byte("health check"), 0644)
	if err != nil {
		return ServiceInfo{
			Status: "down",
			Error:  err.Error(),
		}
	}

	// Clean up
	os.Remove(tempFile)

	return ServiceInfo{
		Status: "up",
	}
}
