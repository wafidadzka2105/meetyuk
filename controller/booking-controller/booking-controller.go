package bookingcontroller

import (
	"ruangrapatbe/model"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (h *BookingHandler) CreateBooking(ctx *fiber.Ctx) error {
	var input model.Booking

	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca input",
			"error":   err.Error(),
		})
	}

	if input.NamaPeminjam == "" || input.Unit == "" || input.Ruangan == ""  || input.Waktu == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "NamaPeminjam, Unit, Ruangan, Tanggal, Waktu",
		})
	}

	response, err := h.booking.CreateBooking(ctx.Context(), input)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": response.Message,
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(response)
}

func (h *BookingHandler) GetAllBooking(ctx *fiber.Ctx) error {
	response, err := h.booking.GetAllBooking(ctx.Context())
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": response.Message,
			"error":   err.Error(),
		})
	}

	return ctx.Status(fiber.StatusAccepted).JSON(response)
}

func (h *BookingHandler) UpdateOneBooking(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID user tidak valid",
		})
	}

	var input model.Booking
	if err := ctx.BodyParser(&input); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca body request",
		})
	}

	result, err := h.booking.UpdateAllBooking(ctx.Context(), objectID, input)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(result)
	}

	if result.Status == "error" {
		return ctx.Status(fiber.StatusNotFound).JSON(result)
	}

	return ctx.Status(fiber.StatusOK).JSON(result)
}

func (h *BookingHandler) DeleteOneBooking(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID user tidak valid",
		})
	}

	delete, err := h.booking.DeleteBooking(ctx.Context(), objectID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON("error")
	}

	return ctx.Status(fiber.StatusOK).JSON(delete)
}