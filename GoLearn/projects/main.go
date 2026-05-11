package main

// /albums - GET, POST
// /albums/:id - GET

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []album{
	{ID: "1", Title: "Hello", Artist: "Jack", Price: 12.34},
	{ID: "2", Title: "Hello", Artist: "Jack", Price: 12.34},
	{ID: "3", Title: "Hello", Artist: "Jack", Price: 12.34},
	{ID: "4", Title: "Hello", Artist: "Jack", Price: 12.34},
}

func getAlbum(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// Add new item
func postAlbums(c *gin.Context) {
	var newAlbum album

	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbum)
	router.POST("/albums", postAlbums)
	router.Run("localhost:8080")
}
