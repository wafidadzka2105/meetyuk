package controller

import "github.com/gofiber/fiber/v2"

type UserController interface {
	CreateUser(ctx *fiber.Ctx) error
	GetAllUser(ctx *fiber.Ctx) error
	UpdateOneUsers(ctx *fiber.Ctx) error
	DeleteOneUsers(ctx *fiber.Ctx) error
	GetAllUnit(ctx *fiber.Ctx) error
	
}

type RuanganController interface {
	CreateRuangan(ctx *fiber.Ctx) error
	GetAllRuangan(ctx *fiber.Ctx) error
	UpdateOneRuangan(ctx *fiber.Ctx) error
	DeleteOneRuangan(ctx *fiber.Ctx) error
	GetOneRuangan(ctx *fiber.Ctx) error
}

type BookingController interface {
	CreateBooking(ctx *fiber.Ctx) error
	GetAllBooking(ctx *fiber.Ctx) error
	UpdateOneBooking(ctx *fiber.Ctx) error
	DeleteOneBooking(ctx *fiber.Ctx) error
	GetBookingByDate(c *fiber.Ctx) error
	UpdateBookingStatus(ctx *fiber.Ctx) error
}

type AuthController interface {
	Login(ctx *fiber.Ctx) error
}
