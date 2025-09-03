package main

import (
	"fmt"
	"os"
	"weather/controllers"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	r.LoadHTMLGlob("templates/**/*.tmpl")

	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.tmpl", gin.H{
			"title": "Hello World",
			"body":  "This is a test",
		})
	})

	r.GET("/get-weather", controllers.GetWeather)

	if err := r.Run(":8081"); err != nil {
		fmt.Fprintf(os.Stderr, "cannot run the srv: %v\n", err)
		os.Exit(1)
	}
}
