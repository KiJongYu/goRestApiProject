package cache

import (
	"context"
	"rest-sample/entity"
	"rest-sample/exception"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisConfig struct {
	Host string
	Port int
}

type RedisSessionCache struct {
	//rdb *redis.Client
	rdb *redis.ClusterClient
}

func NewRedisSessionCache(config *RedisConfig) *RedisSessionCache {
	//rdb := redis.NewClient(&redis.Options{
	//	Addr:     fmt.Sprintf("%s:%d", config.Host, config.Port),
	//	Password: "",
	//	DB:       0,
	//})

	rdb := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:    []string{config.Host + ":" + strconv.Itoa(config.Port)},
		Password: "",
	})
	return &RedisSessionCache{
		rdb: rdb,
	}
}

func (r *RedisSessionCache) Close() {
	r.rdb.Close()
}

func (r *RedisSessionCache) Ping() error {
	_, err := r.rdb.Ping(context.TODO()).Result()
	if err != nil {
		return err
	}
	return nil
}
func (r *RedisSessionCache) GetSession(sessionId string) (*entity.Session, error) {
	value, err := r.rdb.Get(context.TODO(), sessionId).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, exception.ERR_ETC
	}
	var session entity.Session
	session.SessionId = sessionId
	session.SessionValue = []byte(value)
	return &session, nil
}

func (r *RedisSessionCache) SaveSession(session *entity.Session, timeout time.Duration) error {
	if _, err := r.rdb.Set(context.TODO(), session.SessionId, session.SessionValue, timeout).Result(); err != nil {
		return exception.ERR_ETC
	}
	return nil
}

func (r *RedisSessionCache) DeleteSession(sessionId string) error {
	if _, err := r.rdb.Del(context.TODO(), sessionId).Result(); err != nil {
		return exception.ERR_ETC
	}
	return nil
}
