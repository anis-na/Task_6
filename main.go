package main

import "TASK/router"

func main() {
	router := router.New_router()
	router.Start(":8080")
}
