package kafka

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/valyala/fasthttp"

	"rest-sample/utils"
)

func (a *AnyAcom) SendAcom(ac *utils.Context, url string, eventType string, eventMsg map[string]interface{}) error {
	requestBody := map[string]interface{}{
		"eventType": eventType,
		"info":      eventMsg,
	}
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil
	}

	request, response := fasthttp.AcquireRequest(), fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(request)
	defer fasthttp.ReleaseResponse(response)

	request.SetRequestURI(a.domain + url)
	request.Header.SetMethod(fasthttp.MethodPost)
	request.Header.SetContentType("application/json;charset=UTF-8")
	request.Header.Add("x-message-id", ac.MessageId())
	request.Header.Add("x-origin", ac.Origin())

	request.SetBody(jsonData)

	client := &fasthttp.Client{}
	if err := client.Do(request, response); err != nil {
		fmt.Println("Failed to call Candidate")
	}

	// 응답 상태 코드를 확인합니다.
	if response.StatusCode() != fasthttp.StatusOK {
		log.Fatalf("예상치 못한 상태 코드: %d", response.StatusCode())
	}

	// 응답 본문을 출력합니다.
	fmt.Printf("응답 상태 코드: %d\n", response.StatusCode())
	fmt.Printf("응답 본문: %s\n", response.Body())

	return nil
}
