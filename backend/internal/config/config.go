package config

import (
	"log"
	"net/url"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Author struct {
	FullName    string `yaml:"full_name" json:"fullName"`
	Group       string `yaml:"group" json:"group"`
	Institution string `yaml:"institution" json:"institution"`
	Contact     string `yaml:"contact" json:"contact"`
	Experience  string `yaml:"experience" json:"experience"`
	StartDate   string `yaml:"start_date" json:"startDate"`
	EndDate     string `yaml:"end_date" json:"endDate"`
}

type Config struct {
	Author     Author `yaml:"author"`
	Env        string `yaml:"env" env-default:"local"`
	PsqlDB     `yaml:"psql_database" env-required:"true"`
	RedisDB    `yaml:"redis_database" env-required:"true"`
	HTTPServer `yaml:"http_server" env-required:"true"`
}

type PsqlDB struct {
	Address  string `yaml:"address" env:"DB_ADDRESS" env-default:"localhost:5432"`
	User     string `env:"DB_USER" env-required:"true"`
	Password string `env:"DB_PASSWORD" env-required:"true"`
	Name     string `env:"DB_NAME" env-required:"true"`
}

type RedisDB struct {
	Address string `yaml:"address" env:"REDIS_ADDRESS" env-default:"localhost:6379"`
}

type HTTPServer struct {
	Address string `yaml:"address" env:"HTTP_ADDRESS" env-default:"localhost:8080"`
}

func (db *PsqlDB) DBConnString() string {
	u := url.URL{Scheme: "postgres", Host: db.Address, Path: "/" + db.Name, User: url.UserPassword(db.User, db.Password)}
	return u.String()
}

func MustLoad() *Config {
	if err := godotenv.Load("../.env"); err != nil && !os.IsNotExist(err) {
		log.Fatalf("%s", err)
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatalf("CONFIG_PATH environment variable not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("CONFIG_PATH does not exist: %s", configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("cannot read config: %s", err)
	}

	return &cfg
}
