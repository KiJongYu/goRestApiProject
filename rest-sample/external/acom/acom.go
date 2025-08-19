package kafka

import (
	"github.com/sony/gobreaker"
	"rest-sample/external"
)

type AnyAcom struct {
	apiKey string
	domain string
}

var cb *gobreaker.CircuitBreaker

type Config struct {
	ApiKey string
	Domain string
}

const (
	HOME = "/v1/event/home"
)

func NewAcom(conf *Config) *AnyAcom {
	if cb == nil {
		cb = external.NewCircuitBreaker("acom")
	}
	return &AnyAcom{
		apiKey: conf.ApiKey,
		domain: conf.Domain,
	}
}
