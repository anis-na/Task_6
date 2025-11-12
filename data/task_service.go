package data

import (
	"TASK/models"
	"fmt"
)

type Task_service struct {
	Tasks map[string]models.Task
}

func New_task_service() *Task_service {
	return &Task_service{map[string]models.Task{}}
}

func (serv *Task_service) GetAllTasks() []models.Task {
	ans := []models.Task{}
	for _, v := range serv.Tasks {
		ans = append(ans, v)
	}
	return ans
}

func (serv *Task_service) GetTask(id string) (models.Task, error) {
	task, exists := serv.Tasks[id]
	if !exists {
		return task, fmt.Errorf("the task you are looking for does not exist")
	}
	return task, nil

}

func (serv *Task_service) DeleteTask(id string) error {
	_, exists := serv.Tasks[id]
	if !exists {
		return fmt.Errorf("the task you are looking for does not exist")
	}
	delete(serv.Tasks, id)
	return nil
}

func (serv *Task_service) AddTask(task models.Task) {
	serv.Tasks[task.ID] = task
}

func (serv *Task_service) UpdateTask(task models.Task) error {

	_, exists := serv.Tasks[task.ID]
	if !exists {
		return fmt.Errorf("the task you are looking for does not exist")
	}
	serv.Tasks[task.ID] = task
	return nil
}
