package main

import (
	"github.com/gin-gonic/gin"

	"github.com/timu-ryan/go-crud/controllers"
	"github.com/timu-ryan/go-crud/initializers"
)

// package gocrud

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}


func main() {
	
	r := gin.Default()
	
	r.POST("/posts", controllers.PostsCreate)
	r.PUT("/posts/:id", controllers.PostUpdate)

	r.GET("/posts", controllers.PostsIndex)
	r.GET("/posts/:id", controllers.PostShow)

	r.DELETE("posts/:id", controllers.PostDelete)
	
	r.Run()
}

// cd go-crud
// CompileDaemon -command="./go-crud"
