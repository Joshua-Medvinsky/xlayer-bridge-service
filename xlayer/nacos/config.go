package nacos

type Config struct {
	NacosUrls       string `mapstructure:"NacosUrls"`
	NamespaceId     string `mapstructure:"NamespaceId"`
	ApplicationName string `mapstructure:"ApplicationName"`
	ExternalIP      string `mapstructure:"ExternalIP"`
	ExternalPort    int    `mapstructure:"ExternalPort"`
}
