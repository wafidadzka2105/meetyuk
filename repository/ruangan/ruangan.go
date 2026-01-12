package ruangan

import (
	"context"
	"ruangrapatbe/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (u *MRuangan) CreateRuangan(ctx context.Context, input model.Ruangan) (*model.RuanganResponse, error){

	RuanganData := bson.M{
		"namaruangan": 	input.NamaRuangan,
		"idruangan": input.IDRuangan,
		"lantai" : input.Lantai,
		"kapasitas": input.Kapasitas,
		"deskripsi": input.Deskripsi,
	}

	collection := u.db.Collection("ruangan")

	result, err := collection.InsertOne (ctx, RuanganData)
	if err != nil {
		return &model.RuanganResponse{
			Status: "error",
			Message: "Gagal menyimpan data ruangan",
			Data: nil,
		}, err
	}

	return &model.RuanganResponse{
		Status: "success",
		Message: "Ruangan Berhasil dibuat",
		Data: bson.M{
			"id": result.InsertedID,
			"namaruangan": input.NamaRuangan,
			"idruangan": input.IDRuangan,
			"lantai" : input.Lantai,
			"kapasitas": input.Kapasitas,
			"deskripsi": input.Deskripsi,
		},
	}, nil
}

func (u *MRuangan) GetAllRuangan(ctx context.Context) (*model.RuanganResponse, error){
	collection := u.db.Collection("ruangan")

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return &model.RuanganResponse{
			Status:  "error",
			Message: "Gagal mengambil data ruangan",
			Data:    nil,
		}, err
	}
	defer cursor.Close(ctx)

	var ruangans []bson.M

	for cursor.Next(ctx) {
		var ruangan bson.M
		if err := cursor.Decode(&ruangan); err != nil {
			return &model.RuanganResponse{
				Status:  "error",
				Message: "Gagal decode data ruangan",
				Data:    nil,
			}, err
		}

		ruangans = append(ruangans, ruangan)
	}

	if err := cursor.Err(); err != nil {
		return &model.RuanganResponse{
			Status:  "error",
			Message: "Terjadi kesalahan saat membaca data ruangan",
			Data:    nil,
		}, err
	}

	return &model.RuanganResponse{
		Status:  "success",
		Message: "Data ruangan berhasil diambil",
		Data:    ruangans,
	}, nil

}

func (u *MRuangan) GetOneRuangan(ctx context.Context, id primitive.ObjectID) (*model.Ruangan, error) {
	collection := u.db.Collection("ruangan")

	var ruangan model.Ruangan

	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&ruangan)
	if err != nil {
		return nil, err
	}

	return &ruangan, nil
}

 func (u *MRuangan) UpdateAllRuangan(ctx context.Context, id primitive.ObjectID, input model.Ruangan) (*model.RuanganResponse, error){
	collection := u.db.Collection("ruangan")

	updateFields := bson.M{
		"namaruangan": 	input.NamaRuangan,
		"idruangan": input.IDRuangan,
		"lantai" : input.Lantai,
		"kapasitas": input.Kapasitas,
		"deskripsi": input.Deskripsi,
	}
	
	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": updateFields},
	)
	if err != nil {
		return &model.RuanganResponse{
			Status:  "error",
			Message: "Gagal mengupdate data ruangan",
			Data:    nil,
		}, err
	}

	if result.MatchedCount == 0 {
		return &model.RuanganResponse{
			Status:  "error",
			Message: "Ruangan tidak ditemukan",
			Data:    nil,
		}, nil
	}	

	return &model.RuanganResponse{
		Status:  "success",
		Message: "Data Ruangan berhasil diupdate",
		Data: bson.M{
			"id":		id,
			"namaruangan": 	input.NamaRuangan,
			"idruangan": input.IDRuangan,
			"lantai" : input.Lantai,
			"kapasitas": input.Kapasitas,
			"deskripsi": input.Deskripsi,
		},
	}, nil
	
 }

 func (u *MRuangan) DeleteRuangan(ctx context.Context, id primitive.ObjectID) (*model.RuanganResponse, error) {
	collection := u.db.Collection("ruangan")

	result, err := collection.DeleteOne(
		ctx,
		bson.M{"_id": id},
	)
	if err != nil {
		return &model.RuanganResponse{
			Status:  "error",
			Message: "Gagal menghapus data ruangan",
			Data:    nil,
		}, err
	}

	if result.DeletedCount == 0 {
		return &model.RuanganResponse{
			Status:  "error",
			Message: "ruangan tidak ditemukan",
			Data:    nil,
		}, nil
	}

	return &model.RuanganResponse{
		Status:  "success",
		Message: "ruangan berhasil dihapus",
		Data: bson.M{
			"id": id,
		},
	}, nil
}
