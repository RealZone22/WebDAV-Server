package shared

type Config struct {
	Token   string `json:"token"`
	Url     string `json:"url"`
	Port    string `json:"port"`
	RootDir string `json:"root_dir"`
}

var ConfigInstance *Config
