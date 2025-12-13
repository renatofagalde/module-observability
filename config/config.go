package config

type Config struct {
	LogRequestBody     bool
	LogResponseBody    bool
	MaxBodyBytes       int
	LogHeaders         bool
	MaskedHeaders      []string
	SkipBodyPaths      []string
	OnlyLogBodyOnError bool
	RequestIDHeader    string
}

func Default() Config {
	return Config{
		LogRequestBody:     true,
		LogResponseBody:    true,
		MaxBodyBytes:       16 * 1024, // 16KB
		LogHeaders:         true,
		MaskedHeaders:      []string{"authorization", "cookie", "set-cookie", "x-api-key"},
		SkipBodyPaths:      []string{""}, //[]string{"/tokens", "/tokens/", "/tokens/verify", "/login", "/oauth", "/oauth2"},
		OnlyLogBodyOnError: false,
		RequestIDHeader:    "X-Request-ID",
	}
}
