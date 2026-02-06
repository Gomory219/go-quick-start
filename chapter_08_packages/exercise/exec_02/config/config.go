package config

type config struct {
	Connection string
	Port       int
	Username   string
	Password   string
	UseSSL     bool
}

var Cfg config

func init() {
	Cfg = config{
		Connection: "192.168.1.1",
		Port:       3306,
		Username:   "root",
		Password:   "123456",
		UseSSL:     false,
	}
}
