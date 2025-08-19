package api

import (
	"github.com/gofiber/fiber/v2"
	"rest-sample/exception"
)

var errorStatusMap = map[*exception.Error]int{}

func init() {
	errorStatusMap[exception.BadRequest] = fiber.StatusBadRequest
	errorStatusMap[exception.InternalServerError] = fiber.StatusInternalServerError
}

func errorHandler(c *fiber.Ctx) error {
	err := c.Next()
	if err != nil {
		e, ok := err.(*exception.Error)
		if ok {
			status := errorStatusMap[e]
			_ = c.Status(status).JSON(Response{ResultCode: string(e.Code), Result: e.Message})
			return nil
		}
		fe, ok := err.(*fiber.Error)
		if ok {
			_ = c.Status(fe.Code).JSON(Response{ResultCode: exception.ERR_ETC.ResultCode, Result: fe.Message})
			return nil
		}

	}
	return err
}
