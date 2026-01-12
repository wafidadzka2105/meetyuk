package booking

import (
	"context"
	"ruangrapatbe/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (u *MBooking) CreateBooking(ctx context.Context, input model.Booking) (*model.BookingResponse, error) {
	BookingData := bson.M{
		"namapeminjam": input.NamaPeminjam,
		"Unit":         input.Unit,
		"Ruangan":      input.Ruangan,
		"Tanggal":      input.Tanggal,
		"Waktu":        input.Waktu,
		"hidangan": 	input. Hidangan,
	}

	collection := u.db.Collection("booking")

	result, err := collection.InsertOne(ctx, BookingData)
	if err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal menyimpan data Booking",
			Data:    nil,
		}, err
	}

	return &model.BookingResponse{
		Status:  "success",
		Message: "Booking Berhasil dibuat",
		Data: bson.M{
			"id":           result.InsertedID,
			"namapeminjam": input.NamaPeminjam,
			"Unit":         input.Unit,
			"Ruangan":      input.Ruangan,
			"Tanggal":      input.Tanggal,
			"Waktu":        input.Waktu,
			"hidangan": 	input. Hidangan,
		},
	}, nil
}

func (u *MBooking) GetAllBooking(ctx context.Context) (*model.BookingResponse, error) {
	collection := u.db.Collection("booking")

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal mengambil data booking",
			Data:    nil,
		}, err
	}
	defer cursor.Close(ctx)

	var bookings []bson.M

	for cursor.Next(ctx) {
		var booking bson.M
		if err := cursor.Decode(&booking); err != nil {
			return &model.BookingResponse{
				Status:  "error",
				Message: "Gagal decode data booking",
				Data:    nil,
			}, err
		}

		bookings = append(bookings, booking)
	}

	if err := cursor.Err(); err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Terjadi kesalahan saat membaca data booking",
			Data:    nil,
		}, err
	}

	return &model.BookingResponse{
		Status:  "success",
		Message: "Data booking berhasil diambil",
		Data:    bookings,
	}, nil
}

func (u *MBooking) UpdateAllBooking(ctx context.Context, id primitive.ObjectID, input model.Booking) (*model.BookingResponse, error) {
	collection := u.db.Collection("booking")

	updateFields := bson.M{
		"namapeminjam": input.NamaPeminjam,
		"Unit":         input.Unit,
		"Ruangan":      input.Ruangan,
		"Tanggal":      input.Tanggal,
		"Waktu":        input.Waktu,
		"hidangan" : 	input.Hidangan,
	}

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": updateFields},
	)
	if err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal mengupdate data booking",
			Data:    nil,
		}, err
	}

	if result.MatchedCount == 0 {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Booking tidak ditemukan",
			Data:    nil,
		}, nil
	}

	return &model.BookingResponse{
		Status:  "success",
		Message: "Data Booking berhasil diupdate",
		Data: bson.M{
			"id":           id,
			"namapeminjam": input.NamaPeminjam,
			"Unit":         input.Unit,
			"Ruangan":      input.Ruangan,
			"Tanggal":      input.Tanggal,
			"Waktu":        input.Waktu,
			"hidangan" : 	input.Hidangan,
		},
	}, nil

}

func (u *MBooking) DeleteBooking(ctx context.Context, id primitive.ObjectID) (*model.BookingResponse, error) {
	collection := u.db.Collection("booking")

	result, err := collection.DeleteOne(
		ctx,
		bson.M{"_id": id},
	)
	if err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal menghapus data booking",
			Data:    nil,
		}, err
	}

	if result.DeletedCount == 0 {
		return &model.BookingResponse{
			Status:  "error",
			Message: "booking tidak ditemukan",
			Data:    nil,
		}, nil
	}

	return &model.BookingResponse{
		Status:  "success",
		Message: "booking berhasil dihapus",
		Data: bson.M{
			"id": id,
		},
	}, nil
}
