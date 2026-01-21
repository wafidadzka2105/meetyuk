package routes

import (
	authcontroller "ruangrapatbe/controller/auth-controller"
	bookingcontroller "ruangrapatbe/controller/booking-controller"
	ruangancontroller "ruangrapatbe/controller/ruangan-controller"
	usercontroller "ruangrapatbe/controller/user-controller"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(grp fiber.Router) (err error) {
	users := usercontroller.NewUserController(UserRepository)
	ruangans := ruangancontroller.NewRuanganController(RuanganRepository)
	booking := bookingcontroller.NewBoookingController(BookingRepository)
	auth := authcontroller.NewAuthController(UserRepository)

	// ================= USER =================
	groups := grp.Group("/user")
	groups.Post("/create", users.CreateUser)
	groups.Get("/get/all", users.GetAllUser)
	groups.Put("/update/:id", users.UpdateOneUsers)
	groups.Delete("/delete/:id", users.DeleteOneUsers)

	groups.Post("/createruangan", ruangans.CreateRuangan)
	groups.Get("/get/allruangan", ruangans.GetAllRuangan)
	groups.Put("/updateruangan/:id", ruangans.UpdateOneRuangan)
	groups.Delete("/deleteruangan/:id", ruangans.DeleteOneRuangan)
	groups.Get("/get-one/ruangan/:id", ruangans.GetOneRuangan)

	groups.Post("/createbooking", booking.CreateBooking)
	groups.Get("/get/allbooking", booking.GetAllBooking)
	groups.Put("/updatebooking/:id", booking.UpdateOneBooking)
	groups.Delete("/deletebooking/:id", booking.DeleteOneBooking)
	groups.Get("/get/book-ruangan/date", booking.GetBookingByDate)
	groups.Put("/booking/:id/status", booking.UpdateBookingStatus)


	groups.Post("/login", auth.Login)
	return
}
