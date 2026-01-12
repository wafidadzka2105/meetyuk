package user

import (
	"context"
	"errors"
	"log"
	"ruangrapatbe/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func (u *MUser) CreateUser(ctx context.Context, input model.User) (*model.UserResponse, error) {

	userData := bson.M{
		"nama":       input.Nama,
		"idpegawai":  input.IDPegawai,
		"unit":       input.Unit,
		"email":      input.Email,
		"password":   input.Password,
		"notelphone": input.Notelphone,
		"role":       input.Role,
	}

	collection := u.db.Collection("users")

	result, err := collection.InsertOne(ctx, userData)
	if err != nil {
		return &model.UserResponse{
			Status:  "error",
			Message: "Gagal menyimpan data user",
			Data:    nil,
		}, err
	}

	return &model.UserResponse{
		Status:  "success",
		Message: "User berhasil dibuat",
		Data: bson.M{
			"id":         result.InsertedID,
			"nama":       input.Nama,
			"idpegawai":  input.IDPegawai,
			"unit":       input.Unit,
			"email":      input.Email,
			"notelphone": input.Notelphone,
			"role":       input.Role,
		},
	}, nil
}

func (u *MUser) GetAllUser(ctx context.Context) (*model.UserResponse, error) {
	collection := u.db.Collection("users")

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return &model.UserResponse{
			Status:  "error",
			Message: "Gagal mengambil data user",
			Data:    nil,
		}, err
	}
	defer cursor.Close(ctx)

	var users []bson.M

	for cursor.Next(ctx) {
		var user bson.M
		if err := cursor.Decode(&user); err != nil {
			return &model.UserResponse{
				Status:  "error",
				Message: "Gagal decode data user",
				Data:    nil,
			}, err
		}

		users = append(users, user)
	}

	if err := cursor.Err(); err != nil {
		return &model.UserResponse{
			Status:  "error",
			Message: "Terjadi kesalahan saat membaca data user",
			Data:    nil,
		}, err
	}

	return &model.UserResponse{
		Status:  "success",
		Message: "Data user berhasil diambil",
		Data:    users,
	}, nil
}

func (u *MUser) UpdateUser(ctx context.Context, id primitive.ObjectID, input model.User) (*model.UserResponse, error) {
	collection := u.db.Collection("users")

	updateFields := bson.M{
		"nama":       input.Nama,
		"idpegawai":  input.IDPegawai,
		"unit":       input.Unit,
		"email":      input.Email,
		"notelphone": input.Notelphone,
		"role":       input.Role,
	}

	// Update password hanya jika diisi
	if input.Password != "" {
		updateFields["password"] = input.Password
	}

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": updateFields},
	)
	if err != nil {
		return &model.UserResponse{
			Status:  "error",
			Message: "Gagal mengupdate data user",
			Data:    nil,
		}, err
	}

	if result.MatchedCount == 0 {
		return &model.UserResponse{
			Status:  "error",
			Message: "User tidak ditemukan",
			Data:    nil,
		}, nil
	}

	return &model.UserResponse{
		Status:  "success",
		Message: "Data user berhasil diupdate",
		Data: bson.M{
			"id":         id,
			"nama":       input.Nama,
			"idpegawai":  input.IDPegawai,
			"unit":       input.Unit,
			"email":      input.Email,
			"notelphone": input.Notelphone,
			"role":       input.Role,
		},
	}, nil
}

func (u *MUser) DeleteUser(ctx context.Context, id primitive.ObjectID) (*model.UserResponse, error) {
	collection := u.db.Collection("users")

	result, err := collection.DeleteOne(
		ctx,
		bson.M{"_id": id},
	)
	if err != nil {
		return &model.UserResponse{
			Status:  "error",
			Message: "Gagal menghapus data user",
			Data:    nil,
		}, err
	}

	if result.DeletedCount == 0 {
		return &model.UserResponse{
			Status:  "error",
			Message: "User tidak ditemukan",
			Data:    nil,
		}, nil
	}

	return &model.UserResponse{
		Status:  "success",
		Message: "User berhasil dihapus",
		Data: bson.M{
			"id": id,
		},
	}, nil
}

func (u *MUser) GetRoleUser(ctx context.Context, email string) (string, error) {
	collection := u.db.Collection("user")

	filter := bson.M{
		"email": email,
	}

	var result struct {
		Role string `bson:"role"`
	}

	err := collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", errors.New("user tidak ditemukan")
		}
		return "", err
	}

	return result.Role, nil
}

func (u *MUser) GetOneUser(ctx context.Context, email string, password string) (*model.UserDetail, error) {
	log.Println("[GetOneUser] Proses login dimulai")
	log.Println("[GetOneUser] Email:", email)

	collection := u.db.Collection("users")

	// ===============================
	// STEP 1: Cari user berdasarkan email
	// ===============================
	filter := bson.M{
		"email": email,
	}

	var user model.UserDetail

	log.Println("[GetOneUser] Mencari user di database...")
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Println("[GetOneUser] ERROR: Email tidak ditemukan")
			return nil, errors.New("email tidak terdaftar")
		}
		log.Println("[GetOneUser] ERROR: Gagal query database:", err)
		return nil, err
	}

	log.Println("[GetOneUser] User ditemukan:", user.Email)

	// ===============================
	// STEP 2: Validasi password
	// ===============================
	log.Println("[GetOneUser] Memvalidasi password...")
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password), // hash dari DB
		[]byte(password),      // password input user
	)
	if err != nil {
		log.Println("[GetOneUser] ERROR: Password salah")
		return nil, errors.New("password salah")
	}

	log.Println("[GetOneUser] Password valid")

	// ===============================
	// STEP 3: Susun response (tanpa password)
	// ===============================
	response := &model.UserDetail{
		ID:    user.ID,
		Nama:  user.Nama,
		Email: user.Email,
		Role:  user.Role,
	}

	log.Println("[GetOneUser] Login berhasil untuk email:", user.Email)

	return response, nil
}
