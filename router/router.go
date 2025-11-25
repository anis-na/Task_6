package router

import (
	"TASK/controllers"
	"log"

	"github.com/gin-gonic/gin"
)

type Router struct {
	Router     *gin.Engine
	controller *controllers.Controller
}

func New_router() *Router {

	controller := controllers.New_controller()
	if controller == nil {
		log.Fatal("Failed to initialize controller - check MongoDB connection")
	}
	return &Router{gin.Default(), controller}
}

func (router *Router) Start(host string) {
	defer router.controller.Serv.Disconnect()
	router.Router.GET("/tasks", router.controller.Handle_GetAllTasks)
	router.Router.GET("/tasks/:id", router.controller.Handle_GetTask)
	router.Router.POST("/tasks", router.controller.Handle_AddTask)
	router.Router.PUT("/tasks/:id", router.controller.Handle_UPdateTask)
	router.Router.DELETE("/tasks/:id", router.controller.Handle_DeleteTask)
	router.Router.Run(host)
}
