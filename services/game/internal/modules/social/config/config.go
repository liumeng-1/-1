package config

type Config struct {
	Chat ChatConfig `json:"chat"`
}
type ChatConfig struct {
	//过滤词
	FilterWords []string `json:"filter_words"`
	//聊天历史记录配置
	//是否启用历史记录
	Enabled bool `json:"enabled" default:"true"`
	//内容最大长度
	MaxContentLength int `json:"max_content_length" default:"200"`
}
