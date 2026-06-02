package config

// Postgresql数据源配置
type Postgresql struct {
	Enable   bool   `mapstructure:"Enable"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Database string `mapstructure:"database"`
}

// redis配置
type Redis struct {
	Enable   bool   `mapstructure:"Enable"`
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	Db       int    `mapstructure:"db"`
}

// Gin web框架配置
type Gin struct {
	Enable bool   `mapstructure:"Enable"`
	Host   string `mapstructure:"host"`
	Port   string `mapstructure:"port"`
	Log    *Log   `mapstructure:"Log"`
}

// 日志配置
type Log struct {
	Enable     bool   `mapstructure:"Enable"`
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"maxSize"`
	MaxBackups int    `mapstructure:"maxBackups"`
	MaxAge     int    `mapstructure:"maxAge"`
	Compress   bool   `mapstructure:"compress"`
}

type Jwt struct {
	Enable        bool   `mapstructure:"Enable"`
	AccessSecret  string `mapstructure:"AccessSecret"`
	RefreshSecret string `mapstructure:"RefreshSecret"`
}

type Casbin struct {
	Enable    bool   `mapstructure:"Enable"`
	ModelFile string `mapstructure:"ModelPath"`
}

type GlmOcr struct {
	Enable bool   `mapstructure:"Enable"`
	ApiKey string `mapstructure:"ApiKey"`
	Model  string `mapstructure:"Model"`
}

type GlmVision struct {
	Enable bool   `mapstructure:"Enable"`
	ApiKey string `mapstructure:"ApiKey"`
	Model  string `mapstructure:"Model"`
}

type FunAsr struct {
	Enable bool   `mapstructure:"Enable"`
	ApiKey string `mapstructure:"ApiKey"`
	Model  string `mapstructure:"Model"`
}

type FunAsrRealtime struct {
	Enable bool   `mapstructure:"Enable"`
	ApiKey string `mapstructure:"ApiKey"`
	Model  string `mapstructure:"Model"`
}

var (
	DatabaseSetting       *Postgresql
	WebSetting            *Gin
	RedisSetting          *Redis
	LogSetting            *Log
	JwtSetting            *Jwt
	CasbinSetting         *Casbin
	GlmOcrSetting         *GlmOcr
	GlmVisionSetting      *GlmVision
	FunAsrSetting         *FunAsr
	FunAsrRealtimeSetting *FunAsrRealtime
)

// 读取配置到全局变量
func SetupSetting(env string) error {
	s, err := NewSetting(env)
	if err != nil {
		return err
	}

	err = s.ReadSection("Database", &DatabaseSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("Gin", &WebSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("Redis", &RedisSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("Log", &LogSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("Jwt", &JwtSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("Casbin", &CasbinSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("GlmOcr", &GlmOcrSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("GlmVision", &GlmVisionSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("FunAsr", &FunAsrSetting)
	if err != nil {
		return err
	}

	err = s.ReadSection("FunAsrRealtime", &FunAsrRealtimeSetting)
	if err != nil {
		return err
	}
	return nil
}
