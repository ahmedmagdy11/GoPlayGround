package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func testRouter(requestContext *gin.Context) {
	requestContext.JSON(http.StatusOK,gin.H{
		"message": "ok",
	})
}

func main() {
	router := gin.Default()
	router.GET("/test", testRouter)
	fmt.Println("Server is running on port 8000")
	router.Run("localhost:8000")
}
