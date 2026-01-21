package usercontroller

import (
	"ruangrapatbe/model"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func (h *UsersHandler) CreateUser(ctx *fiber.Ctx) error {
	var input model.User

	// Parsing body JSON ke struct User
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca input",
			"error":   err.Error(),
		})
	}

	// Validasi sederhana
	if input.Nama == "" || input.Email == "" || input.Password == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Nama, Email, dan Password harus diisi",
		})
	}
	
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal mengenkripsi password",
			"error":   err.Error(),
		})
	}

	// Ganti password asli dengan password hasil hash
	input.Password = string(hashedPassword)

	// Panggil repository CreateUser
	response, err := h.users.CreateUser(ctx.Context(), input)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": response.Message,
			"error":   err.Error(),
		})
	}

	// Response sukses
	return ctx.Status(fiber.StatusCreated).JSON(response)
}


func (h *UsersHandler) GetAllUser(ctx *fiber.Ctx) error {
	response, err := h.users.GetAllUser(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": response.Message,
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusAccepted).JSON(response)
}

func (h *UsersHandler) UpdateOneUsers(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID user tidak valid",
		})
	}

	var input model.User
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca body request",
		})
	}

	result, err := h.users.UpdateUser(ctx.Context(), objectID, input)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(result)
	}

	if result.Status == "error" {
		return ctx.Status(fiber.StatusNotFound).JSON(result)
	}

	return ctx.Status(fiber.StatusOK).JSON(result)
}

func (h *UsersHandler) DeleteOneUsers(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID user tidak valid",
		})
	}

	delete, err := h.users.DeleteUser(ctx.Context(), objectID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON("error")
	}

	return ctx.Status(fiber.StatusOK).JSON(delete)
}

func (h *UsersHandler) GetAllUnit(ctx *fiber.Ctx) error {
	units, err := h.users.GetAllUnit(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal mengambil data unit",
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   units,
	})
}


