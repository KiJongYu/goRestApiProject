package oauth

import (
	"github.com/sony/gobreaker"
	"rest-sample/external"
)

type Oauth struct {
	Cb         *gobreaker.CircuitBreaker
	BcomConfig Config
}

type Config struct {
	Domain       string
	ClientId     string
	ClientSecret string
}

var cb *gobreaker.CircuitBreaker

func NewBcom(conf *Config) *Oauth {
	if cb == nil {
		cb = external.NewCircuitBreaker("bcom")
	}
	return &Oauth{
		Cb:         cb,
		BcomConfig: *conf,
	}
}
