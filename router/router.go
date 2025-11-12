package router

import (
	"TASK/controllers"

	"github.com/gin-gonic/gin"
)

type Router struct {
	Router     *gin.Engine
	controller controllers.Controller
}

func New_router() *Router {
	return &Router{gin.Default(), *controllers.New_controller()}
}

func (router *Router) Start(host string) {
	router.Router.GET("/tasks", router.controller.Handle_GetAllTasks)
	router.Router.GET("/tasks/:id", router.controller.Handle_GetTask)
	router.Router.POST("/tasks", router.controller.Handle_AddTask)
	router.Router.PUT("/tasks/:id", router.controller.Handle_UPdateTask)
	router.Router.DELETE("/tasks/:id", router.controller.Handle_DeleteTask)
	router.Router.Run(host)
}
