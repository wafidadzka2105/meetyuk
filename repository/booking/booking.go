package booking

import (
	"context"
	"ruangrapatbe/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (u *MBooking) CreateBooking(ctx context.Context, input model.Booking) (*model.BookingResponse, error) {
	collection := u.db.Collection("booking")

	// 🔥 TAMBAHAN (WAJIB)
	// Ambil awal & akhir hari dari tanggal yang dipilih user
	startDate := time.Date(
		input.Tanggal.Year(),
		input.Tanggal.Month(),
		input.Tanggal.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	endDate := startDate.Add(24 * time.Hour)

	// 🔒 CEK DOUBLE BOOKING
	// HANYA cek booking yang:
	// - tanggal SAMA (1 hari itu)
	// - ruangan sama
	// - waktu sama
	// - status SUDAH DISETUJUI
	filter := bson.M{
		"Ruangan": input.Ruangan,
		"Waktu":   input.Waktu,
		"status":  "Disetujui",
		"Tanggal": bson.M{
			"$gte": startDate,
			"$lt":  endDate,
		},
	}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal mengecek booking",
			Data:    nil,
		}, err
	}

	if count > 0 {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Slot waktu sudah dibooking",
			Data:    nil,
		}, nil
	}

	// ✅ AMAN → INSERT
	BookingData := bson.M{
		"namapeminjam": input.NamaPeminjam,
		"Unit":         input.Unit,
		"Ruangan":      input.Ruangan,
		"Tanggal":      input.Tanggal,
		"Waktu":        input.Waktu,
		"hidangan":     input.Hidangan,
		"status":       "Menunggu",
	}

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
			"hidangan":     input.Hidangan,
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
		"hidangan":     input.Hidangan,
		"status":       input.Status,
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
			"ruangan":      input.Ruangan,
			"tanggal":      input.Tanggal,
			"waktu":        input.Waktu,
			"hidangan":     input.Hidangan,
			"status":       input.Status,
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

func (u *MBooking) GetBookingByDate(ctx context.Context, date time.Time) (*model.BookingResponse, error) {
	collection := u.db.Collection("booking")

	startDate := time.Date(
		date.Year(), date.Month(), date.Day(),
		0, 0, 0, 0, time.Local,
	)

	endDate := startDate.Add(24 * time.Hour)

	filter := bson.M{
	"Tanggal": bson.M{
		"$gte": startDate,
		"$lt":  endDate,
	},
	"status": bson.M{
		"$in": []string{"Menunggu", "Disetujui"},
	},
}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal mengambil data booking",
		}, err
	}

	var bookings []model.Booking
	if err := cursor.All(ctx, &bookings); err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal decode data booking",
		}, err
	}

	return &model.BookingResponse{
		Status:  "success",
		Message: "Data booking berdasarkan tanggal",
		Data:    bookings,
	}, nil
}


func (u *MBooking) UpdateBookingStatus(
	ctx context.Context,
	id primitive.ObjectID,
	status string,
) (*model.BookingResponse, error) {

	collection := u.db.Collection("booking")

	update := bson.M{
		"$set": bson.M{
			"status": status,
		},
	}

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		update,
	)
	if err != nil {
		return &model.BookingResponse{
			Status:  "error",
			Message: "Gagal update status booking",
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
		Message: "Status booking berhasil diperbarui",
		Data: bson.M{
			"id":     id,
			"status": status,
		},
	}, nil
}



