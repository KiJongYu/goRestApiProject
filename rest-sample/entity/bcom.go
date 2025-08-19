package entity

type BCom struct {
	UserNo      string `json:"user_no"`
	Exp         int    `json:"exp"`
	Active      bool   `json:"active"`
	CountryCode string `json:"country_code"`
	Error       string `json:"error"`
}
