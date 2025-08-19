package exception

import (
	"encoding/json"
)

var (
	OK                 = newOpenApiError("0000", 200) // OK
	ERR_NODATA         = newOpenApiError("0010", 200) // 데이터가 없음
	ERR_USER_NOT_FOUND = newOpenApiError("0001", 400) // 부분 OK(하나의 명령어에 여러가지 데이터 조회 및 변경 요청이 포함되어 전달되어 응답되는 경우, 부분적 성공에 때한 응답)
	ERR_MSG            = newOpenApiError("0002", 400) // 전문오류
	ERR_ETC            = newOpenApiError("9999", 400) // 기타오류
)

type OpenApiError struct {
	ResultCode string
	Status     int
}

func (e *OpenApiError) Error() string {
	jsonBytes, err := json.Marshal(e)
	if err != nil {
		return "{\"resultCode\":\"0010\", \"status\":200}"
	}
	return string(jsonBytes)
}

func newOpenApiError(resultCode string, status int) *OpenApiError {
	return &OpenApiError{
		ResultCode: resultCode,
		Status:     status,
	}
}
