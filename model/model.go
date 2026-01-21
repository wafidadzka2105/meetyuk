package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Payload struct {
	User string    `json:"user"`
	Role string    `json:"role"`
	Exp  time.Time `json:"exp"`
	Iat  time.Time `json:"iat"`
	Nbf  time.Time `json:"nbf"`
}

type User struct {
	Nama       string `json:"nama" bson:"nama"`
	IDPegawai  string `json:"idpegawai" bson:"idpegawai"`
	Unit       string `json:"unit" bson:"unit"`
	Email      string `json:"email" bson:"email"`
	Password   string `json:"password" bson:"password"`
	Notelphone string `json:"notelphone" bson:"notelphone"`
	Role       string `json:"role" bson:"role"`
}

type UserResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type Ruangan struct {
    NamaRuangan string `json:"namaruangan" bson:"namaruangan"`
    IDRuangan   string `json:"idruangan" bson:"idruangan"`
    Lantai      int    `json:"lantai" bson:"lantai"`
    Kapasitas   int    `json:"kapasitas" bson:"kapasitas"`
    Deskripsi   string `json:"deskripsi" bson:"deskripsi"`
}


type RuanganResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"massage"`
	Data    interface{} `json:"data,omitempty"`
}

type Booking struct {
	NamaPeminjam string    `json:"namapeminjam" bson:"namapeminjam"`
	Unit         string    `json:"unit" bson:"unit"`
	Ruangan      string    `json:"ruangan" bson:"ruangan"`
	Tanggal      time.Time `json:"tanggal" bson:"tanggal"`
	Waktu        string    `json:"waktu" bson:"waktu"`
	Hidangan     string    `json:"hidangan" bson:"hidangan"`
	Status       string    `json:"status" bson:"status"`
}

type BookingResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"massage"`
	Data    interface{} `json:"data,omitempty"`
}

type UserDetail struct {
	ID         primitive.ObjectID `json:"id" bson:"_id"`
	Nama       string             `json:"nama" bson:"nama"`
	IDPegawai  string             `json:"idpegawai" bson:"idpegawai"`
	Unit       string             `json:"unit" bson:"unit"`
	Email      string             `json:"email" bson:"email"`
	Password   string             `json:"password" bson:"password"`
	Notelphone string             `json:"notelphone" bson:"notelphone"`
	Role       string             `json:"role" bson:"role"`
}

type Login struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

type Unit struct {
	ID      primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	NamaUnit string            `json:"nama_unit" bson:"nama_unit"`
}

