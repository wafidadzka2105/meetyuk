package bookingcontroller

import (
	"ruangrapatbe/controller"
	"ruangrapatbe/repository"
	
)

type BookingHandler struct {
	booking repository.BookingRepository
}

func NewBoookingController(booking repository.BookingRepository) controller.BookingController{
	return &BookingHandler{
		booking: booking,
	}
}