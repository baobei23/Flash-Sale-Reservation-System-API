package api

type Application struct {
	Config Config
}

type Config struct {
	Port string
	Db   DbConfig
}

type DbConfig struct {
	Addr         string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}
