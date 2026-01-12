package config

import "os"

func init() {
	PublicKey = os.Getenv("PUBLICKEY")
	PrivateKey = os.Getenv("PRIVATEKEY")
	Dbconnect = "mongodb+srv://adzkamukhayyar:xNNNl52LIXnGxAhd@cluster0.y0205.mongodb.net/?appName=Cluster0"
	Dbname = "RuangRapat"
}
