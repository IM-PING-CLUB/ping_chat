package conf

type DynamoDB struct {
	AccessKey   string `yaml:"access_key"`
	SecretKey   string `yaml:"secret_key"`
	Endpoint    string `yaml:"endpoint"`
	Region      string `yaml:"region"`
	TablePrefix string `yaml:"table_prefix"`
	DisableSSL  bool   `yaml:"disable_ssl"`
	MaxRetries  int    `yaml:"max_retries"`
}
