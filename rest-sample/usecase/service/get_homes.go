package service

import (
	"rest-sample/entity"
	"rest-sample/gateway"
	"rest-sample/utils"

	"github.com/gofiber/fiber/v2"
)

func GetHomes(c *fiber.Ctx, ac *utils.Context, repository gateway.Repository) (*[]entity.GetHomes, error) {

	items := []entity.GetHomes{}

	return &items, nil
}
