package gateway

import (
	"rest-sample/entity"
	"time"
)

//go:generate mockgen -destination=../mock/cache.go -package=mock reader/gateway Cache
type Cache interface {
	SessionCache
}

type SessionCache interface {
	SaveSession(session *entity.Session, timeout time.Duration) error
	GetSession(sessionId string) (*entity.Session, error)
	DeleteSession(sessionId string) error
	Ping() error
}
