package config

import "github.com/spf13/viper"

type Setting struct {
	vp *viper.Viper
}

var sections = make(map[string]interface{})

// 读取配置
func NewSetting(setName string) (*Setting, error) {
	vp := viper.New()
	vp.AddConfigPath("./configs") // 指定配置文件的路径

	// 设置配置文件名
	configName := "config." + setName
	vp.SetConfigName(configName)
	vp.SetConfigType("yaml")

	err := vp.ReadInConfig()
	if err != nil {
		return nil, err
	}

	s := &Setting{vp}
	return s, nil
}

// 读取指定的一段
func (s *Setting) ReadSection(k string, v interface{}) error {
	err := s.vp.UnmarshalKey(k, v)
	if err != nil {
		return err
	}

	if _, ok := sections[k]; !ok {
		sections[k] = v
	}
	return nil
}
