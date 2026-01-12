package ruangan

import "go.mongodb.org/mongo-driver/mongo"

func NewRuanganTable(db *mongo.Client) *MRuangan {
	return &MRuangan{
		db: db.Database("RuangRapat"),
	}
}

type MRuangan struct{
	db *mongo.Database
}