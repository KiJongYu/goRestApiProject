package oauth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"rest-sample/entity"
	"rest-sample/exception"
	"rest-sample/utils"
	"strings"
	"time"
)

func (a *Oauth) AuthToken(ac *utils.Context) (*entity.BCom, error) {
	domain := strings.ReplaceAll(a.BcomConfig.Domain, "{CountryCode}", strings.ToLower(ac.CountryCode()))
	path := "/bcom/user"

	token := strings.TrimPrefix("testKey", "Bearer ")
	requestBody := url.Values{}
	requestBody.Set("token", token)

	req, err := http.NewRequestWithContext(ac.UserContext(), http.MethodPost, domain+path, strings.NewReader(requestBody.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Add("Accept", "application/json")

	// 프로덕션 환경에서 권장되는 http.Client 설정
	client := &http.Client{
		// 전체 요청에 대한 타임아웃을 10초로 설정
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if resp == nil || resp.Body == nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var responseObject entity.BCom
	if err := json.Unmarshal(bodyBytes, &responseObject); err != nil {
		return nil, exception.ERR_ETC
	}
	return &responseObject, nil
}
