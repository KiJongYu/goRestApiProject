package com

import (
	"fmt"
	"os"
	"rest-sample/exception"
	"rest-sample/gateway"
	"rest-sample/utils"

	"github.com/gofiber/fiber/v2"
)

var oauthSwitch string
var newOauthSwitch string

func init() {
	oauthSwitch = os.Getenv("OAUTH")
	newOauthSwitch = os.Getenv("NEW_OAUTH")
}

func CheckHeader(c *fiber.Ctx, repository gateway.Repository, ac *utils.Context, cache gateway.Cache) error {
	return check(c, repository, ac, cache, []string{}, "N")
}

func CheckHeaderAndLogin(c *fiber.Ctx, repository gateway.Repository, ac *utils.Context, cache gateway.Cache) error {
	return check(c, repository, ac, cache, []string{}, "Y")
}

func check(c *fiber.Ctx, repository gateway.Repository, ac *utils.Context, cache gateway.Cache, tokenCheckYn string) error {
	fmt.Println("체크")
	return exception.OK
}
