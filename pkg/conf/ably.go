package conf

type Ably struct {
	Key                      string `yaml:"key"`
	Token                    string `yaml:"token"`
	ClientID                 string `yaml:"client_id"`
	Environment              string `yaml:"environment"`
	RestHost                 string `yaml:"rest_host"`
	RealtimeHost             string `yaml:"realtime_host"`
	EchoMessages             bool   `yaml:"echo_messages"`
	IdempotentRESTPublishing bool   `yaml:"idempotent_rest_publishing"`
	HTTPRequestTimeout       int64  `yaml:"http_request_timeout"`
	HTTPOpenTimeout          int64  `yaml:"http_open_timeout"`
	HTTPMaxRetryCount        int    `yaml:"http_max_retry_count"`
}
