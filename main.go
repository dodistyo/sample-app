package main
import (
    "fmt"
    "github.com/gin-gonic/gin"
	"math/rand"
	"time"
	"net/http"
)
func main() {
    fmt.Println("Hello world") //change this string value to test auto reload
    r := gin.Default()

	r.GET("/cpu", func(c *gin.Context) {
		// Run CPU intensive calculations for the specified duration
		end := time.Now().Add(5 * time.Second)
		for time.Now().Before(end) {
			for i := 0; i < 100000; i++ {
				_ = rand.Float64() * rand.Float64()
			}
		}
		c.JSON(200, gin.H{
			"message": "cpu load was generated",
		})
	})

	r.GET("/memory", func(c *gin.Context) {
		// Allocate the specified amount of memory
		sizeMB := 200
		data := make([]byte, sizeMB*1024*1024)
		for i := range data {
			data[i] = byte(i % 256)
		}
		// Keep the allocated memory in use for a certain period
		time.Sleep(30 * time.Second)
		c.JSON(200, gin.H{
			"message": "memory load was generated",
		})
	})

	r.POST("/send-data", func(c *gin.Context) {
		var requestData map[string]interface{}

		// Bind JSON from the request body
		if err := c.BindJSON(&requestData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Add additional property
		requestData["message"] = "You just send a data"

		// Return the modified JSON
		c.JSON(http.StatusOK, requestData)
	})

	r.GET("/version", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"version": "1.0.0",
		})
	})

	r.Run()
}