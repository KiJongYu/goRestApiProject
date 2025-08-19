package api

import (
	"github.com/gofiber/fiber/v2"
	"rest-sample/entity"
	"rest-sample/exception"
	"rest-sample/usecase/com"
	"rest-sample/usecase/service"
	"rest-sample/utils"
)

type GetHomesItem struct {
	Item []entity.GetHomes `json:"item"`
}

func (a *Api) GetHomes(c *fiber.Ctx, ac *utils.Context) (interface{}, error) {
	err := com.CheckHeaderAndLogin(c, a.repository, ac, a.cache)
	if err != exception.OK {
		return nil, err
	}
	items, err := service.GetHomes(c, ac, a.repository)
	if err != nil {
		return nil, err
	}
	return &GetHomesItem{
		Item: *items,
	}, nil
}

func (a *Api) GetHome(c *fiber.Ctx, ac *utils.Context) (interface{}, error) {
	homeId := c.Params("homeId")
	if homeId == "" || homeId == ":homeId" {
		return nil, exception.ERR_NODATA
	}
	err := com.CheckHeaderAndLogin(c, a.repository, ac, a.cache)
	if err != exception.OK {
		return nil, err
	}
	home, err := service.GetHome(ac, a.repository, homeId)
	if err != nil {
		return nil, err
	}
	return home, nil
}
