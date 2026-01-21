package bookingcontroller

import (
	"ruangrapatbe/model"
	"time"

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

	if input.NamaPeminjam == "" || input.Unit == "" || input.Ruangan == "" || input.Waktu == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "NamaPeminjam, Unit, Ruangan, Tanggal, Waktu wajib diisi",
		})
	}

	response, err := h.booking.CreateBooking(ctx.Context(), input)

	// 🔴 SLOT BENTROK (DOUBLE BOOKING)
	if response != nil && response.Status == "error" &&
		response.Message == "Slot waktu sudah dibooking" {
		return ctx.Status(fiber.StatusConflict).JSON(response) // 409
	}

	// 🔴 ERROR SISTEM
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": response.Message,
			"error":   err.Error(),
		})
	}

	// ✅ SUCCESS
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

func (h *BookingHandler) GetBookingByDate(c *fiber.Ctx) error {
	dateStr := c.Query("date")

	if dateStr == "" {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Parameter date wajib diisi",
		})
	}

	parsedDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Format tanggal harus YYYY-MM-DD",
		})
	}

	result, err := h.booking.GetBookingByDate(c.Context(), parsedDate)
	if err != nil {
		return c.Status(500).JSON(result)
	}

	return c.JSON(result)
}

func (h *BookingHandler) UpdateBookingStatus(c *fiber.Ctx) error {
	idParam := c.Params("id")

	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "ID booking tidak valid",
		})
	}

	var body struct {
		Status string `json:"status"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal membaca body request",
		})
	}

	if body.Status == "" {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Status wajib diisi",
		})
	}

	result, err := h.booking.UpdateBookingStatus(
		c.Context(),
		objectID,
		body.Status,
	)

	if err != nil {
		return c.Status(500).JSON(result)
	}

	return c.JSON(result)
}

