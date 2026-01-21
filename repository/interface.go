package repository

import (
	"context"
	"ruangrapatbe/model"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRepository interface {
	CreateUser(ctx context.Context, input model.User) (*model.UserResponse, error)
	GetAllUser(ctx context.Context) (*model.UserResponse, error)
	UpdateUser(ctx context.Context, id primitive.ObjectID, input model.User) (*model.UserResponse, error)
	DeleteUser(ctx context.Context, id primitive.ObjectID) (*model.UserResponse, error)
	GetRoleUser(ctx context.Context, email string) (string, error)
	GetOneUser(ctx context.Context, email string, password string) (*model.UserDetail, error)
// Tambahan: ambil semua unit
	GetAllUnit(ctx context.Context) ([]string, error)
}


type RuanganRepository interface {
	CreateRuangan(ctx context.Context, input model.Ruangan) (*model.RuanganResponse, error)
	GetAllRuangan(ctx context.Context) (*model.RuanganResponse, error)
	UpdateAllRuangan(ctx context.Context, id primitive.ObjectID, input model.Ruangan) (*model.RuanganResponse, error)
	DeleteRuangan(ctx context.Context, id primitive.ObjectID) (*model.RuanganResponse, error)
	GetOneRuangan(ctx context.Context, id primitive.ObjectID) (*model.Ruangan, error)
}

type BookingRepository interface {
	CreateBooking(ctx context.Context, input model.Booking) (*model.BookingResponse, error)
	GetAllBooking(ctx context.Context) (*model.BookingResponse, error)
	UpdateAllBooking(ctx context.Context, id primitive.ObjectID, input model.Booking) (*model.BookingResponse, error)
	DeleteBooking(ctx context.Context, id primitive.ObjectID) (*model.BookingResponse, error)
	GetBookingByDate(ctx context.Context, date time.Time) (*model.BookingResponse, error)
	UpdateBookingStatus(ctx context.Context, id primitive.ObjectID, status string) (*model.BookingResponse, error)
}

