package entity

import (
	"encoding/json"
	"rest-sample/exception"
)

type Session struct {
	SessionId    string
	SessionValue []byte
}

func NewSession(sessionId string, v interface{}) (*Session, error) {
	if sessionId == "" {
		return nil, exception.ERR_NODATA
	}

	value, err := json.Marshal(v)
	if err != nil {
		return nil, exception.ERR_NODATA
	}

	session := Session{SessionId: sessionId, SessionValue: value}
	return &session, nil
}

func GetSessionValue(session Session, v interface{}) error {
	err := json.Unmarshal([]byte(session.SessionValue), &v)
	if err != nil {
		return exception.ERR_NODATA
	}
	return nil
}
