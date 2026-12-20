package config

import (
	"fmt"
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	DB      DBConfig
	Log     LogConfig
	S3      S3Config
	JWT     JWTConfig
	Payment PaymentConfig
}

type DBConfig struct {
	Host     string `env:"DB_HOST"`
	Port     int    `env:"DB_PORT"`
	User     string `env:"DB_USER"`
	Password string `env:"DB_PASSWORD"`
	Name     string `env:"DB_NAME"`
	SSLMode  string `env:"DB_SSLMODE"`
}

type S3Config struct {
	AccessKeyID     string `env:"S3_ACCESS_KEY_ID"`
	SecretAccessKey string `env:"S3_SECRET_KEY"`
	BucketName      string `env:"S3_BUCKET_NAME"`
	Region          string `env:"S3_REGION"`
	S3Endpoint      string `env:"S3_ENDPOINT"`
}

type JWTConfig struct {
	SecretKey  string        `env:"JWT_SECRET" env-required:"true"`
	AccessTTL  time.Duration `env:"JWT_ACCESS_TTL" env-default:"30m"`
	RefreshTTL time.Duration `env:"JWT_REFRESH_TTL" env-default:"30d"`
}

type PaymentConfig struct {
	MerchantLogin  string `env:"PAYMENT_MERCHANT_LOGIN" env-required:"true"`
	PasswordFirst  string `env:"PAYMENT_PASSWORD_FIRST" env-required:"true"`
	PasswordSecond string `env:"PAYMENT_PASSWORD_SECOND" env-required:"true"`
	IsTest         bool   `env:"PAYMENT_IS_TEST" env-default:"true"`
	SuccessURL     string `env:"PAYMENT_SUCCESS_URL" env-required:"true"`
	FailURL        string `env:"PAYMENT_FAIL_URL" env-required:"true"`
	CallbackURL    string `env:"PAYMENT_CALLBACK_URL" env-required:"true"`
}

type LogConfig struct {
	LogLevel string `env:"LOG_LEVEL"`
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Name,
		c.SSLMode,
	)
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Информация: .env файл не найден, читаем системные переменные")
	}

	var cfg Config

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalf("Ошибка чтения конфигурации: %v", err)
	}

	return &cfg
}
