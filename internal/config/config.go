package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Http_server struct {
	Addr string `yaml:"address" env:"ENV" env-required:"true"`
}

type Config struct {
	Env          string `yaml:"env" env:"ENV" env-required:"true"` //env-default:"production"
	Storage_path string `yaml:"storage_path" env-required:"true"`  //these are struct tags
	Http_server  `yaml:"http_server"`
}

func MustLoad() *Config {
	var configPath string //this variable will contain the path

	configPath = os.Getenv("CONFIG_PATH") //ya toh path env se aaega

	if configPath == "" {
		flags := flag.String("config", "", "path to the configuration file") //ya phir flags se aaega
		flag.Parse()

		configPath = *flags

		if configPath == "" { //agar abi bhi path nhi mila toh hume program ko aage badhne nhi dena h
			log.Fatal("Config path is not found") //woh fatal error pass krega
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) { //agar path pr koi file hi nhi h toh bhi
		log.Fatalf("Config file does not exist: %s", configPath) //hume program ko wahi rok dena h
	}

	//now serialising the config struct
	var cfg Config

	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("Cannot read config file: %s", err.Error())
	}

	return &cfg
}
