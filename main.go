package main

import (
	"github.com/gin-gonic/gin"

)

func main() {
	router := gin.Default()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello World",
		})
	})

	router.GET("/hello/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(200, gin.H{
			"message": "Hello, " + name + "!",
		})
	})

	router.POST("/login", func(c *gin.Context) {
		var loginData struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := c.ShouldBindJSON(&loginData); err != nil {
			c.JSON(400, gin.H{
				"error": "Invalid request body",
			})
			return
		}

		if loginData.Email == "fwwzzahran@gmail.com" && loginData.Password == "pw123" {
			c.JSON(200, gin.H{
				"message": "Login Successfully",
			})
		} else {
			c.JSON(401, gin.H{
				"message": "Invalid credentials",
			})
		}
	})

	router.GET("/user", func(c *gin.Context) {
		name := c.Query("name")

		if name == "" {
			c.JSON(400, gin.H{
				"message": "Name parameter is missing",
			})
			return
		}

		c.JSON(200, gin.H{
			"message": "Hello, " + name + "!",
		})
	})

	router.Run(":8080")
}
