package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rest-sample/entity"
	"rest-sample/exception"
	"rest-sample/utils"
	"rest-sample/utils/redis"
	"runtime/debug"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func (a *Api) Decorator(f func(c *fiber.Ctx, ac *utils.Context) (interface{}, error)) fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if v := recover(); v != nil {
				c.Status(exception.ERR_ETC.Status)
				result := map[string]string{}
				result["panic"] = fmt.Sprint(v)
				result["stack"] = string(debug.Stack())
				_ = c.JSON(Response{ResultCode: exception.ERR_ETC.ResultCode, Result: result})
			}
		}()

		ac := utils.NewContext(c.Path(), c.Method())
		if clientId := c.Params("clientId"); clientId != "" {
			ac.SetClientId(clientId)
		} else if clientId = c.Get("x-client-id"); clientId != "" {
			ac.SetClientId(clientId)
		}

		var checkDeviceHome []entity.CheckDeviceHome
		redisSession, _ := redis.GetSample1List(a.cache)
		if redisSession != nil {
			jsonValue := redisSession.SessionValue
			_ = json.Unmarshal(jsonValue, &checkDeviceHome)
		}
		if len(checkDeviceHome) > 0 {
			response := Response{ResultCode: exception.OK.ResultCode, Result: ""}
			return c.JSON(response)
		}

		bestMatchedPattern := utils.ConvertToCurlyBracesPath(c.Route().Path)

		ac.SetBestMatchedPattern(bestMatchedPattern)
		ac.SetCountryCode(c.Get("x-country-code"))
		ac.SetMessageId(c.Get("x-message-id"))

		headers := c.GetReqHeaders()
		lowerCaseHeader := make(http.Header)
		for key, value := range headers {
			lowerCaseHeader[strings.ToLower(key)] = value
		}

		ac.SetUserContext(c.UserContext())

		response, err := f(c, ac)
		if err != nil {
			jsonString := err.Error()
			var openApiError exception.OpenApiError
			var result string
			err = json.Unmarshal([]byte(jsonString), &openApiError)
			if err != nil {
				openApiError = exception.OpenApiError{ResultCode: exception.ERR_ETC.ResultCode, Status: exception.ERR_ETC.Status}
				result = jsonString
			}
			c.Status(openApiError.Status)
			response = Response{ResultCode: openApiError.ResultCode, Result: result}
		} else {
			response = Response{ResultCode: exception.OK.ResultCode, Result: response}
		}

		return c.JSON(response)
	}
}
