package utils

import (
	"github.com/valyala/fasthttp"
	"strings"
)

const emptyJSON = "{}"
const emptyString = ""

func getBodyAsString(byteBody []byte) string {
	if byteBody == nil || len(byteBody) == 0 {
		return emptyJSON
	}

	var builder strings.Builder
	builder.Write(byteBody)
	body := builder.String()

	if strings.TrimSpace(body) == "" {
		return emptyJSON
	}
	return body
}

func GetRequestBody(request *fasthttp.Request) string {
	if request == nil {
		return emptyJSON
	}

	return getBodyAsString(request.Body())
}

func GetRequestBodyByte(request *fasthttp.Request) []byte {
	if request == nil {
		return []byte(emptyJSON)
	}

	body := request.Body()

	if body == nil || len(body) == 0 {
		return []byte(emptyJSON)
	}
	return body
}

func GetResponseBody(response *fasthttp.Response) string {
	if response == nil {
		return emptyJSON
	}

	body, err := response.BodyUncompressed()
	if err != nil {
		return emptyJSON
	}
	return getBodyAsString(body)
}

func GetResponseBodyByte(response *fasthttp.Response) []byte {
	if response == nil {
		return []byte(emptyJSON)
	}

	body, err := response.BodyUncompressed()
	if err != nil {
		return []byte(emptyJSON)
	}
	if body == nil || len(body) == 0 {
		return []byte(emptyJSON)
	}
	return body
}

func GetHeader(request *fasthttp.Request, key string) string {
	if request == nil || key == "" {
		return emptyString
	}

	return string(request.Header.Peek(key))
}

func GetOriginalURL(request *fasthttp.Request) string {
	if request == nil {
		return emptyString
	}

	return string(request.Header.RequestURI())
}

func CopyMethod(request *fasthttp.Request) string {
	if request == nil {
		return emptyString
	}

	return string(request.Header.Method())
}

// CopyHeader 함수는 map[string][]string 타입의 맵을 깊은 복사(deep copy)하여 반환합니다.
// 각 키에 대한 슬라이스도 새로 복사하여 원본과 독립적인 데이터를 보장합니다.
//
// 매개변수:
// - src: 복사할 원본 map[string][]string.
//
// 반환값:
// - 원본 맵과 동일한 키-값(슬라이스) 쌍을 가진 새로운 []byte.
//
// 사용 예제:
// originalMap := map[string][]string{"Header1": {"Value1", "Value2"}, "Header2": {"Value3"}}
// copiedMap := copyMap(originalMap)
//
// copiedMap을 수정해도 originalMap에는 영향을 주지 않습니다.
func CopyHeader(src map[string][]string) []byte {
	dst := make(map[string][]string)
	for key, values := range src {
		// 슬라이스 복사
		copiedValues := make([]string, len(values))
		copy(copiedValues, values)

		// 복사된 슬라이스를 맵에 저장
		dst[key] = copiedValues
	}
	return MarshalToJsonByte(dst)
}

// CopyBody 함수는 []byte 타입의 요청 본문을 깊은 복사하여 반환합니다.
// 이 함수는 원본 슬라이스와 독립적인 새로운 슬라이스를 생성하여,
// 고루틴 등에서 안전하게 사용할 수 있도록 합니다.
//
// 매개변수:
// - body: 복사할 원본 []byte.
//
// 반환값:
// - 원본과 동일한 데이터를 가진 새로운 []byte 슬라이스.
func CopyBody(body []byte) []byte {
	copiedBody := make([]byte, len(body))
	copy(copiedBody, body)
	return copiedBody
}
