package models

type Todo struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	User_id     int    `json:"user_id`
}

type TodoRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	User_id     int    `json:"user_id"`
}

type TodoResponse struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	User_name   string `json:"user_name"`
}
