package booking

import "go.mongodb.org/mongo-driver/mongo"

func NewBookingTable(db *mongo.Client) *MBooking {
	return &MBooking{
		db: db.Database("RuangRapat"),
	}
}

type MBooking struct {
	db *mongo.Database
}