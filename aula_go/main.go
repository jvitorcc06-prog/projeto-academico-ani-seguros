package main

import (
	"aula_go/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Servir arquivos estáticos
	r.Static("/static", "./static")
	r.StaticFile("/", "./static/index.html")

	// Rotas da API
	r.GET("/ping", handlers.PingHandler)
	r.POST("/ola", handlers.OlaHandler)
	r.POST("/validate", handlers.ValidateHandler)

	r.Run(":8080")
}
