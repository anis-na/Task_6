package controllers

import (
	"TASK/data"
	"TASK/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	Serv *data.Task_service
}

func New_controller() *Controller {
	controller, err := data.New_task_service()
	if err == nil {
		return &Controller{controller}
	}
	return nil

}

func (contr *Controller) Handle_GetAllTasks(ctx *gin.Context) {
	ans, err := contr.Serv.GetAllTasks()
	if err == nil {
		ctx.IndentedJSON(http.StatusOK, ans)
	} else {
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
	}
}

func (contr *Controller) Handle_GetTask(ctx *gin.Context) {
	id := ctx.Param("id")
	task, err := contr.Serv.GetTask(id)
	if err != nil {
		if err.Error() == "the task you are looking for does not exist" {
			ctx.IndentedJSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

	} else {
		ctx.IndentedJSON(http.StatusOK, task)
	}

}
func (contr *Controller) Handle_DeleteTask(ctx *gin.Context) {
	id := ctx.Param("id")
	err := contr.Serv.DeleteTask(id)
	if err != nil {
		if err.Error() == "the task you are looking for does not exist" {
			ctx.IndentedJSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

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
		err := contr.Serv.AddTask(task)
		if err == nil {
			ctx.IndentedJSON(http.StatusCreated, nil)
		} else {
			ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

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
		err := contr.Serv.UpdateTask(task)
		if err == nil {
			ctx.IndentedJSON(http.StatusOK, nil)
		} else {
			if err.Error() == "the task you are looking for does not exist" {
				ctx.IndentedJSON(http.StatusNotFound, gin.H{"error": err.Error()})
			} else {
				ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
		}
	}

}
