package controllers

import (
	"TASK/data"
	"TASK/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	serv *data.Task_service
}

func New_controller() *Controller {
	return &Controller{data.New_task_service()}
}

func (contr *Controller) Handle_GetAllTasks(ctx *gin.Context) {
	ctx.IndentedJSON(http.StatusOK, contr.serv.GetAllTasks())
}

func (contr *Controller) Handle_GetTask(ctx *gin.Context) {
	id := ctx.Param("id")
	task, err := contr.serv.GetTask(id)
	if err != nil {
		ctx.IndentedJSON(http.StatusNotFound, gin.H{
			"error": "task not found",
		})
	} else {
		ctx.IndentedJSON(http.StatusOK, task)
	}

}
func (contr *Controller) Handle_DeleteTask(ctx *gin.Context) {
	id := ctx.Param("id")
	err := contr.serv.DeleteTask(id)
	if err != nil {
		ctx.IndentedJSON(http.StatusNotFound, gin.H{
			"error": "task not found",
		})
	} else {
		ctx.IndentedJSON(http.StatusOK, nil)
	}

}

func (contr *Controller) Handle_AddTask(ctx *gin.Context) {
	var task models.Task
	err := ctx.BindJSON(&task)

	if err != nil {
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": "task structure not compatible",
		})
	} else {
		contr.serv.AddTask(task)
		ctx.IndentedJSON(http.StatusCreated, nil)
	}

}

func (contr *Controller) Handle_UPdateTask(ctx *gin.Context) {
	var task models.Task
	err := ctx.BindJSON(&task)

	if err != nil {
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": "task structure not compatible",
		})
	} else {
		contr.serv.UpdateTask(task)
		ctx.IndentedJSON(http.StatusOK, nil)
	}

}
