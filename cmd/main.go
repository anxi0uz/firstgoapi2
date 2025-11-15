package main

import (
	"firstapi/internal/handlers"
	"firstapi/internal/storage"
	"firstapi/pkg"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("No dotenv files found")
	}

	dbconn, err := storage.Newconnect(pkg.GetDbStr())

	if err != nil {
		fmt.Println(err)
	}

	userstorage := storage.NewUserStorage(dbconn)
	todostorage := storage.NewTodoStorage(dbconn)

	todoHandler := handlers.NewTodoHandler(todostorage)
	userHandler := handlers.NewUserHandler(userstorage)

	router := handlers.NewRouter(userHandler, todoHandler)
	fmt.Println("Starting on 8080")
	log.Fatal((http.ListenAndServe(":8080", router)))

}
