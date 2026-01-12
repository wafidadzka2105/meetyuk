package routes

import (
	"ruangrapatbe/repository/booking"
	"ruangrapatbe/repository/ruangan"
	"ruangrapatbe/repository/user"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

func Init(db *mongo.Client){
	UserRepository = user.NewUserTable(db)
	RuanganRepository = ruangan.NewRuanganTable(db)
	BookingRepository = booking.NewBookingTable(db)
}

func Router(app *fiber.App) (err error){
	api := app.Group("/api")

	err = UserRoutes(api)
	if err != nil{
		return err
	}

	return
}