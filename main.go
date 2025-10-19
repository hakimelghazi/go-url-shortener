package main

import ( 
	"github.com/gin-gonic/gin"
	"github.com/hakimelghazi/go-url-shortener/store"
	"github.com/hakimelghazi/go-url-shortener/handler"
	"fmt"
)
func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hey Go URL Shortener !",
		})
	})


	r.POST("/create-short-url", func(c *gin.Context) {

		handler.CreateShortUrl(c)
	})

	r.GET("/:shortUrl", func(c *gin.Context){

		handler.HandleShortUrlRedirect(c)
	})

	// Initialize the store before starting the server
	store.InitializeStore()

	err := r.Run(":8888")
	if err != nil {
		panic(fmt.Sprintf("Failed to start the web server - Error: %v", err))
	}


}
