package config

import (
	"os"
)

// Inportant note: Only for local dev! On stage / Prod appropriate roles should be used
type AwsConfig struct {
	Region     string
	AccessKey  string
	SecretKey  string
	S3Endpoint string
}

/*
Followed Singleton pattern for config, Considering the app size & better readability. Kindly maintain the same &
don't directly use Getenv  on service layer or else where.
Alternative: Dependency injection of cfg is a good alt, but readability would be affected.
*/
type Config struct {
	Env        string
	AwsConfig  AwsConfig
	ServerPort string
	S3Bucket   string
}

var instance *Config

func getEnvWithDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func Init() {
	if instance != nil {
		return
	}

	instance = &Config{
		Env: getEnvWithDefault("ENV", "dev"),
		AwsConfig: AwsConfig{
			Region:     getEnvWithDefault("AWS_REGION", ""),
			AccessKey:  getEnvWithDefault("AWS_ACCESS_KEY", ""),
			SecretKey:  getEnvWithDefault("AWS_SECRET_KEY", ""),
			S3Endpoint: getEnvWithDefault("AWS_S3_ENDPOINT", ""),
		},
		ServerPort: getEnvWithDefault("SERVER_PORT", "3000"),
		S3Bucket:   getEnvWithDefault("S3_BUCKET", ""),
	}
}

func GetInstance() *Config {
	return instance
}

func GetEnv() string {
	return instance.Env
}

func GetAwsRegion() string {
	return instance.AwsConfig.Region
}

func GetServerPort() string {
	return instance.ServerPort
}

func GetS3Bucket() string {
	return instance.S3Bucket
}
