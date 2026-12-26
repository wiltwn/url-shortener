package main

import (
	"url-shortener/cmd/api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	routes.RoutesReg(r)

	r.Run(":8080")
}
