package authcontroller

import (
	"ruangrapatbe/controller"
	"ruangrapatbe/repository"
)

type AuthHandler struct {
	user repository.UserRepository
}

func NewAuthController(user repository.UserRepository) controller.AuthController {
	return &AuthHandler{
		user: user,
	}
}
