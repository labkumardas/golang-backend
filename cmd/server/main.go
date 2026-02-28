package main

import (
	"log"

	"golang-backend/config"
	"golang-backend/middleware"
	"golang-backend/pkg/cors"
	"golang-backend/pkg/logger"
	"golang-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.Load()
	logger.Init()

	err := config.ConnectMongo()
	if err != nil {
		log.Fatal(err)
	}

	r := gin.New()

	r.Use(cors.New(cors.DefaultConfig()))
	r.Use(middleware.Logger())
	r.Use(middleware.ErrorHandler())

	routes.Setup(r)

	r.Run(":" + config.App.Port)
}
