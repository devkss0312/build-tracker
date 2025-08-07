package main

import (
	"log"
	"net/http"
	"os"
	"time"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Build 모델 정의
type Build struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CommitID  string    `gorm:"type:varchar(40);not null" json:"commit_id"`
	DockerTag string    `gorm:"type:varchar(255);not null" json:"docker_tag"`
	Status    string    `gorm:"type:varchar(20);not null" json:"status"`
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

var db *gorm.DB

func initDB() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "user:pass@tcp(127.0.0.1:3306)/db?charset=utf8mb4&parseTime=True&loc=Local"
	}

	var err error
	for i := 1; i <= 10; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			sqlDB, err := db.DB()
			if err == nil {
				err = sqlDB.Ping()
			}
			if err == nil {
				log.Println("✅ DB 연결 성공")
				// 테이블 자동 생성
				if err := db.AutoMigrate(&Build{}); err != nil {
					log.Fatalf("AutoMigrate 실패: %v", err)
				}
				return
			}
		}

		log.Printf("❌ DB 연결 실패 (%d/10): %v", i, err)
		time.Sleep(5 * time.Second)
	}

	log.Fatalf("❌ 최종 DB 연결 실패: %v", err)
}

func main() {
	initDB()

	r := gin.Default()

	// POST /builds
	r.POST("/builds", func(c *gin.Context) {
		var build Build
		if err := c.ShouldBindJSON(&build); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := db.Create(&build).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, build)
	})

	// GET /builds/:id
	r.GET("/builds/:id", func(c *gin.Context) {
		var build Build
		if err := db.First(&build, c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Build not found"})
			return
		}
		c.JSON(http.StatusOK, build)
	})

	// PUT /builds/:id
	r.PUT("/builds/:id", func(c *gin.Context) {
		var build Build
		if err := db.First(&build, c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Build not found"})
			return
		}

		var input Build
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 업데이트
		if err := db.Model(&build).Updates(input).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, build)
	})

	// DELETE /builds/:id
	r.DELETE("/builds/:id", func(c *gin.Context) {
		var build Build
		if err := db.First(&build, c.Param("id")).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Build not found"})
			return
		}

		if err := db.Delete(&build).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.Status(http.StatusNoContent) // 204 No Content
	})

	r.Run(":8080")
}