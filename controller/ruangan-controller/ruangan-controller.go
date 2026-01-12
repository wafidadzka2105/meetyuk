package ruangancontroller

import (
	"ruangrapatbe/model"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (h *RuanganHandler) CreateRuangan(ctx *fiber.Ctx) error {
	var input model.Ruangan

	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca input",
			"error":   err.Error(),
		})
	}

	if input.NamaRuangan == "" || input.IDRuangan == "" || input.Kapasitas == 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "NamaRuangan, IDRuangan, Lantai, Kapasitas, Hidangan, Deskripsi",
		})
	}

	response, err := h.ruangan.CreateRuangan(ctx.Context(), input)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": response.Message,
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(response)
}

func (h *RuanganHandler) GetAllRuangan(ctx *fiber.Ctx) error {
	response, err := h.ruangan.GetAllRuangan(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": response.Message,
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusAccepted).JSON(response)
}

func (h *RuanganHandler) GetOneRuangan(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID user tidak valid",
		})
	}

	response, err := h.ruangan.GetOneRuangan(ctx.Context(), objectID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON("error")
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (h *RuanganHandler) UpdateOneRuangan(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID user tidak valid",
		})
	}

	var input model.Ruangan
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca body request",
		})
	}

	result, err := h.ruangan.UpdateAllRuangan(ctx.Context(), objectID, input)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(result)
	}

	if result.Status == "error" {
		return ctx.Status(fiber.StatusNotFound).JSON(result)
	}

	return ctx.Status(fiber.StatusOK).JSON(result)
}

func (h *RuanganHandler) DeleteOneRuangan(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID user tidak valid",
		})
	}

	delete, err := h.ruangan.DeleteRuangan(ctx.Context(), objectID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON("error")
	}

	return ctx.Status(fiber.StatusOK).JSON(delete)
}
