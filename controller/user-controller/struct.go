package usercontroller

import (
	"ruangrapatbe/controller"
	"ruangrapatbe/repository"
)

type UsersHandler struct {
	users repository.UserRepository
}

func NewUserController(users repository.UserRepository) controller.UserController {
	return &UsersHandler{
		users: users,
	}
}
