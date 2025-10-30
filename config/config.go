package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App           AppConfig
	Otel          OtelConfig
	DB            DbConfig
	Redis         RedisConfig
	Rabbit        RabbitConfig
	AccountCenter AccountCenterConfig
	Grpc          GrpcConfig
}

type AppConfig struct {
	Env             string        `envconfig:"APP_ENV" default:"local"`
	RestNativePort  int           `envconfig:"APP_REST_NATIVE_PORT" default:"4000"`
	RestFiberPort   int           `envconfig:"APP_REST_FIBER_PORT" default:"4000"`
	GrpcPort        int           `envconfig:"APP_GRPC_PORT" default:"50000"`
	ReadTimeout     time.Duration `envconfig:"APP_READ_TIMEOUT" default:"30s"`
	WriteTimeout    time.Duration `envconfig:"APP_WRITE_TIMEOUT" default:"30s"`
	GracefulTimeout time.Duration `envconfig:"APP_GRACEFUL_TIMEOUT" default:"30s"`
	Name            string        `envconfig:"APP_NAME" default:"boilerplate"`
	Version         string        `envconfig:"APP_VERSION" default:"1.0.0"`
	LogLevel        int           `envconfig:"APP_LOG_LEVEL" default:"0"`
}

type OtelConfig struct {
	Host string `envconfig:"OTEL_HOST" default:"18.142.50.91"`
	Port string `envconfig:"OTEL_PORT" default:"4317"`
}

type DbConfig struct {
	Protocol          string        `envconfig:"DB_PROTOCOL" default:"mongodb"`
	Address           string        `envconfig:"DB_ADDRESS" default:"localhost:27017"`
	Name              string        `envconfig:"DB_NAME" default:"test"`
	Username          string        `envconfig:"DB_USERNAME" default:"guest"`
	Password          string        `envconfig:"DB_PASSWORD" default:"guest"`
	MaxConnOpen       int           `envconfig:"DB_MAX_CONN_OPEN" default:"10"`
	MaxConnIdle       int           `envconfig:"DB_MAX_CONN_IDLE" default:"10"`
	MaxConnLifetime   time.Duration `envconfig:"DB_MAX_CONN_LIFETIME" default:"6000s"`
	ProductCollection string        `envconfig:"DB_PRODUCT_COLLECTION" default:"test"`
	Option            string        `envconfig:"DB_OPTION" default:"test"`
}

type RedisConfig struct {
	Db        int    `envconfig:"REDIS_DB" default:"0"`
	Host      string `envconfig:"REDIS_HOST" default:"localhost"`
	Port      int    `envconfig:"REDIS_PORT" default:"6379"`
	Username  string `envconfig:"REDIS_USERNAME" default:""`
	Password  string `envconfig:"REDIS_PASSWORD" default:""`
	EnableTLS bool   `envconfig:"REDIS_ENABLE_TLS" default:"false"`
}

type RabbitConfig struct {
	Protocol                string `envconfig:"RABBIT_PROTOCOL" default:"amqp"`
	Host                    string `envconfig:"RABBIT_HOST" default:"localhost"`
	Port                    int    `envconfig:"RABBIT_PORT" default:"5672"`
	Username                string `envconfig:"RABBIT_USERNAME" default:"guest"`
	Password                string `envconfig:"RABBIT_PASSWORD" default:"guest"`
	CreateProductWorker     int    `envconfig:"RABBIT_CREATE_PRODUCT_WORKER" default:"1"`
	EditProductWorker       int    `envconfig:"RABBIT_EDIT_PRODUCT_WORKER" default:"1"`
	DeleteProductWorker     int    `envconfig:"RABBIT_DELETE_PRODUCT_WORKER" default:"1"`
	BulkCreateProductWorker int    `envconfig:"RABBIT_BULK_CREATE_PRODUCT_WORKER" default:"1"`
}

type AccountCenterConfig struct {
	Host         string `envconfig:"ACCOUNT_CENTER_HOST" default:"localhost"`
	ClientId     string `envconfig:"ACCOUNT_CENTER_CLIENT_ID" default:"guest"`
	ClientSecret string `envconfig:"ACCOUNT_CENTER_CLIENT_SECRET" default:"guest"`
	Env          string `envconfig:"APP_ENV" default:"local"`
}

type GrpcConfig struct {
	ProductHost string `envconfig:"GRPC_PRODUCT_HOST" default:"localhost:50000"`
}

func LoadConfig() (Config, error) {
	vpr := viper.New()

	vpr.SetConfigFile(".env")
	vpr.AddConfigPath("./../")
	vpr.AutomaticEnv()

	_ = vpr.ReadInConfig()

	return Config{
		App: AppConfig{
			Env:             vpr.GetString("APP_ENV"),
			RestNativePort:  vpr.GetInt("APP_REST_NATIVE_PORT"),
			RestFiberPort:   vpr.GetInt("APP_REST_FIBER_PORT"),
			GrpcPort:        vpr.GetInt("APP_GRPC_PORT"),
			ReadTimeout:     vpr.GetDuration("APP_READ_TIMEOUT"),
			WriteTimeout:    vpr.GetDuration("APP_WRITE_TIMEOUT"),
			GracefulTimeout: vpr.GetDuration("APP_GRACEFUL_TIMEOUT"),
			Name:            vpr.GetString("APP_NAME"),
			Version:         vpr.GetString("APP_VERSION"),
			LogLevel:        vpr.GetInt("APP_LOG_LEVEL"),
		},
		Otel: OtelConfig{
			Host: vpr.GetString("OTEL_HOST"),
			Port: vpr.GetString("OTEL_PORT"),
		},
		DB: DbConfig{
			Protocol:          vpr.GetString("DB_PROTOCOL"),
			Address:           vpr.GetString("DB_ADDRESS"),
			Name:              vpr.GetString("DB_NAME"),
			Username:          vpr.GetString("DB_USERNAME"),
			Password:          vpr.GetString("DB_PASSWORD"),
			MaxConnOpen:       vpr.GetInt("DB_MAX_CONN_OPEN"),
			MaxConnIdle:       vpr.GetInt("DB_MAX_CONN_IDLE"),
			MaxConnLifetime:   vpr.GetDuration("DB_MAX_CONN_LIFETIME"),
			ProductCollection: vpr.GetString("DB_PRODUCT_COLLECTION"),
			Option:            vpr.GetString("DB_OPTION"),
		},
		Redis: RedisConfig{
			Db:        vpr.GetInt("REDIS_DB"),
			Host:      vpr.GetString("REDIS_HOST"),
			Port:      vpr.GetInt("REDIS_PORT"),
			Username:  vpr.GetString("REDIS_USERNAME"),
			Password:  vpr.GetString("REDIS_PASSWORD"),
			EnableTLS: vpr.GetBool("REDIS_ENABLE_TLS"),
		},
		Rabbit: RabbitConfig{
			Protocol:                vpr.GetString("RABBIT_PROTOCOL"),
			Host:                    vpr.GetString("RABBIT_HOST"),
			Port:                    vpr.GetInt("RABBIT_PORT"),
			Username:                vpr.GetString("RABBIT_USERNAME"),
			Password:                vpr.GetString("RABBIT_PASSWORD"),
			CreateProductWorker:     vpr.GetInt("RABBIT_CREATE_PRODUCT_WORKER"),
			EditProductWorker:       vpr.GetInt("RABBIT_EDIT_PRODUCT_WORKER"),
			DeleteProductWorker:     vpr.GetInt("RABBIT_DELETE_PRODUCT_WORKER"),
			BulkCreateProductWorker: vpr.GetInt("RABBIT_BULK_CREATE_PRODUCT_WORKER"),
		},
		AccountCenter: AccountCenterConfig{
			Host:         vpr.GetString("ACCOUNT_CENTER_HOST"),
			ClientId:     vpr.GetString("ACCOUNT_CENTER_CLIENT_ID"),
			ClientSecret: vpr.GetString("ACCOUNT_CENTER_CLIENT_SECRET"),
			Env:          vpr.GetString("APP_ENV"),
		},
		Grpc: GrpcConfig{
			ProductHost: vpr.GetString("GRPC_PRODUCT_HOST"),
		},
	}, nil
}
