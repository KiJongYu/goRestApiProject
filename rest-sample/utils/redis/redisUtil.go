package redis

import (
	"rest-sample/entity"
	"rest-sample/gateway"
	"time"
)

const (
	KEY_SAMPLE1 = "GO-RESTAPI-SAMPLE1:"
	KEY_SAMPLE2 = "GO-RESTAPI-SAMPLE2:"
)

func GetSample1List(cache gateway.Cache) (*entity.Session, error) {
	key := KEY_SAMPLE1 + "NONE"
	return cache.GetSession(key)
}

func SetSample1List(value any, timeout time.Duration, cache gateway.Cache) error {
	key := KEY_SAMPLE1 + "NONE"
	session, _ := entity.NewSession(key, value)
	err := cache.SaveSession(session, timeout)
	return err
}

func GetSample2List(id string, cache gateway.Cache) (*entity.Session, error) {
	key := KEY_SAMPLE2 + "NONE"
	return cache.GetSession(key)
}

func SetSample2List(id string, value any, timeout time.Duration, cache gateway.Cache) error {
	key := KEY_SAMPLE2 + id
	session, _ := entity.NewSession(key, value)
	err := cache.SaveSession(session, timeout)
	return err
}
