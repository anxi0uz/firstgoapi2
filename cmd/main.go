package main

import (
	"firstapi/internal/handlers"
	"firstapi/internal/storage"
	"fmt"
	"net/http"
)

func main() {
	dbconn, err := storage.Newconnect("postgres://postgres:pass1234@localhost:5431/goosedb")
	if err != nil {
		fmt.Println(err)
	}
	userstorage := storage.NewUserStorage(dbconn)
	todostorage := storage.NewTodoStorage(dbconn)
	todoHandler := handlers.NewTodoHandler(todostorage)
	userHandler := handlers.NewUserHandler(userstorage)
	router := handlers.NewRouter(userHandler, todoHandler)
	fmt.Println("Starting on 8080")
	error := http.ListenAndServe(":8080", router)
	if error != nil {
		fmt.Println("Failed to start, error:", error)
	}

}
