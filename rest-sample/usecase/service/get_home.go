package service

import (
	"rest-sample/entity"
	"rest-sample/gateway"
	"rest-sample/utils"
)

func GetHome(ac *utils.Context, repository gateway.Repository, homeId string) (*entity.GetHome, error) {
	userHome, err := repository.UserHome(ac.ClientId(), homeId)
	if err != nil {
		return nil, err
	}
	roomList := []entity.Room{}
	roomList = append(roomList, entity.Room{RoomId: utils.StrToStrPointer("a")})
	roomList = append(roomList, entity.Room{RoomId: utils.StrToStrPointer("b")})

	return &entity.GetHome{
		HomeId:   userHome.HomeId,
		HomeName: userHome.HomeName,
		RoomList: roomList,
	}, nil
}
