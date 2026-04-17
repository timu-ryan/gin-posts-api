package main

import (
	"github.com/timu-ryan/go-crud/initializers"
	"github.com/timu-ryan/go-crud/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})
}
