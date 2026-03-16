package config

type Config struct {
	Name      string
	Addr      string
	Host      string
	Jwt       Jwt
	Mongo     Mongo
	Tlog      Tlog
	Langchain Langchain
	Upload    Upload
	Redis     Redis
	Ws        WsConfig
}

type Jwt struct {
	Secret string
	Expire int64
}

type Mongo struct {
	User     string
	Password string
	Hosts    []string
	Port     int
	Database string
}

type Tlog struct {
	Mode  int
	Label string
}

type Langchain struct {
	Url    string
	ApiKey string
}

type Upload struct {
	SavePath string
	Host     string
}

type Redis struct {
	Addr     string
	Password string
	DB       int
}

type WsConfig struct {
	Addr string
}
