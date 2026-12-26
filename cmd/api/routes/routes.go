package routes

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UrlShortener struct {
	ID int `json:"id"`
	LongURL string `json:"longurl"`
	ShortUrl string `json:"shorturl"`
}

var urlshorteners = []UrlShortener{}
var nextID = 1

func RoutesReg(r *gin.Engine) {
	api := r.Group("/api")
	api.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "Connection is good",
			"status": http.StatusOK,
		})
	})
	// get All Urls
	api.GET("/urls", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, urlshorteners)
	})

	// get Urls per ID
	api.GET("/urls/:id", func(ctx *gin.Context) {
		id, _ := strconv.Atoi(ctx.Param("id"))

		for _, b := range urlshorteners {
			if b.ID == id {
				ctx.JSON(http.StatusOK, b)
				return
			}
		}

		ctx.JSON(404, gin.H{"error": "URL Not Found"})
	})

	// Create Short Url
	api.POST("/urls", func(ctx *gin.Context) {
		var newShortUrl UrlShortener

		if err := ctx.ShouldBindJSON(&newShortUrl); err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}

		newShortUrl.ID = nextID
		nextID++

		urlshorteners = append(urlshorteners, newShortUrl)
		ctx.JSON(201, newShortUrl)
	})

		// Delete Short Url
}
