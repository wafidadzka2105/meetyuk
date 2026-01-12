package user

import "go.mongodb.org/mongo-driver/mongo"

func NewUserTable(db *mongo.Client) *MUser {
	return &MUser{
		db: db.Database("RuangRapat"),
	}
}

type MUser struct {
	db *mongo.Database
}
