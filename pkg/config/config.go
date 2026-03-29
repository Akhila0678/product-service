package config

import "os"

type Config struct {
	Port         string
	GRPCPort     string
	Env          string
	MongoURI     string
	MongoDatabase string
	GCPProjectID string
	GCPRegion    string
}

func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8081"),
		GRPCPort:      getEnv("GRPC_PORT", "9091"),
		Env:           getEnv("ENV", "development"),
		MongoURI:      getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase: getEnv("MONGO_DATABASE", "productdb"),
		GCPProjectID:  getEnv("GCP_PROJECT_ID", ""),
		GCPRegion:     getEnv("GCP_REGION", "us-central1"),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
