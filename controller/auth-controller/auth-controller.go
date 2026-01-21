package authcontroller

import (
	"ruangrapatbe/config"
	"ruangrapatbe/config/middleware"
	"ruangrapatbe/model"

	"github.com/gofiber/fiber/v2"
)

func (h *AuthHandler) Login(ctx *fiber.Ctx) error {
	var input model.Login

	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca input",
			"error":   err.Error(),
		})
	}

	if input.Email == "" || input.Password == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Email dan password wajib diisi",
		})
	}

	user, err := h.user.GetOneUser(ctx.Context(), input.Email, input.Password)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	token, err := middleware.EncodeforHours(
		user.ID.Hex(),
		user.Role,
		config.PrivateKey,
		24,
	)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membuat token",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Login berhasil",
		"data": fiber.Map{
			"user": fiber.Map{
				"id":    user.ID.Hex(),
				"nama":  user.Nama,
				"email": user.Email,
				"role":  user.Role,
				"unit":  user.Unit,
			},
			"token": token,
		},
	})
}
