package models

type User struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type UserRequest struct {
	Name string `json:"name"`
}

type UserResponse struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}
