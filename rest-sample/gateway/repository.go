package gateway

import (
	"rest-sample/entity"
)

type Repository interface {
	UserHome(userNo string, homeId string) (*entity.UserHome, error)
	CheckDeviceHome(deviceId string) *entity.CheckDeviceHome
	ServiceCodeInfo(serviceCode string) (*entity.ServiceCodeInfo, error)
}
