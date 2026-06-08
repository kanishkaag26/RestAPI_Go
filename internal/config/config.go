package config

type Http_server struct {
	Addr string
}

type Config struct {
	Env          string
	Storage_path string
	Http_server
}
