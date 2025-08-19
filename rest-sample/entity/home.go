package entity

import "database/sql"

type Room struct {
	RoomId    *string `json:"roomId"`
	RoomName  *string `json:"roomName"`
	RoomOrder int     `json:"roomOrder"`
}

type CheckDeviceHome struct {
	AppType *string
	HomeId  *string `json:"homeId,omitempty"`
}

type UserHome struct {
	HomeId   *string `json:"homeId"`
	HomeName *string `json:"homeName"`
}

type ServiceCodeInfo struct {
	ServiceCode sql.NullString `json:"serviceCode"`
	AppType     sql.NullString `json:"appType"`
	Description sql.NullString `json:"description"`
}

type GetHome struct {
	HomeId   *string `json:"homeId"`
	HomeName *string `json:"homeName"`
	RoomList []Room  `json:"RoomList"`
}

type GetHomes struct {
	HomeId   *string `json:"homeId"`
	HomeName *string `json:"homeName"`
	RoomList []Room  `json:"RoomList"`
}
