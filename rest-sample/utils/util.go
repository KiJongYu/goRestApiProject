package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

func CreateMessageId() string {
	uuid := uuid.New().String()
	return base64.URLEncoding.EncodeToString([]byte(uuid))
}

func Stringify(data map[string]interface{}) string {
	dataBytes, _ := json.Marshal(data)
	dataString := string(dataBytes)
	return dataString
}
func MakeSliceUnique(s []string) []string {
	keys := make(map[string]struct{})
	res := make([]string, 0)
	for _, val := range s {
		if _, ok := keys[val]; ok {
			continue
		} else {
			keys[val] = struct{}{}
			res = append(res, val)
		}
	}
	return res
}
func Contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}
func ContainsIgnoreCase(s []string, str string) bool {
	for _, v := range s {
		if strings.EqualFold(v, str) {
			return true
		}
	}
	return false
}

// Only for comparing string and *string
func Equals(first any, second any) bool {
	if first == nil || second == nil {
		return false
	}

	var f string
	if reflect.TypeOf(first).Kind() == reflect.String {
		f = first.(string)
	} else if reflect.TypeOf(first).Kind() == reflect.Pointer {
		if reflect.ValueOf(first).IsNil() {
			return false
		}
		fp := first.(*string)
		f = *fp
	} else {
		return false
	}
	var s string
	if reflect.TypeOf(second).Kind() == reflect.String {
		s = second.(string)
	} else if reflect.TypeOf(second).Kind() == reflect.Pointer {
		if reflect.ValueOf(second).IsNil() {
			return false
		}
		sp := second.(*string)
		s = *sp
	} else {
		return false
	}
	if f == s {
		return true
	}
	return false
}

func ToString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func FloatToString(f any) *string {
	str := fmt.Sprint(f)
	return &str
}

func CopyString(p *string) *string {
	if p == nil {
		return nil
	}
	str := *p
	return &str
}

func StrToStrPointer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func AnyToStr(a any) string {
	if a == nil {
		return ""
	}
	s := fmt.Sprintf("%v", a)
	return s
}

func EmptyString() *string {
	emptyStr := ""
	return &emptyStr
}

func IsAirconModelJson(deviceType string, modelName string) bool {
	var deviceTypeLength = len([]rune(deviceType))
	if !strings.HasPrefix(modelName, "NW") && deviceTypeLength == 3 && deviceType[0:1] == "4" {
		return true
	}
	return false
}
func DeviceIdMacAddress(deviceId string) string {
	macAddress := ""
	if deviceId != "" {
		macAddress = strings.Split(deviceId, "-")[len(strings.Split(deviceId, "-"))-1]
		var length = len([]rune(macAddress))
		if length != 12 {
			macAddress = ""
		}
	}
	return macAddress
}
func CopyStruct(dest any, src any) {
	s, _ := json.Marshal(src)
	_ = json.Unmarshal(s, dest)
}

func ExtractParams(src any, size int) []any {
	params := []any{}
	e := reflect.ValueOf(src).Elem()
	for i := 0; i < size; i++ {
		params = append(params, e.Field(i).Addr().Interface())
	}
	return params
}

func IfStrNil(input *string, target string) *string {
	if input == nil {
		return &target
	}
	return input
}
func IfStrEmpty(input string, target string) string {
	if input == "" {
		return target
	}
	return input
}

func HasText(str *string) bool {
	if str == nil || *str == "" {
		return false
	}
	for _, c := range *str {
		if !unicode.IsSpace(c) {
			return true
		}
	}
	return false
}

func GenerateEmpSignature(timestamp string, appKey string) string {
	h := hmac.New(sha256.New, []byte(appKey))
	h.Write([]byte(timestamp))

	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func UrlEncode(str string) string {
	result := ""
	if str != "" {
		result = strings.ReplaceAll(url.QueryEscape(str), "\\+", "%20")
	}
	return result
}

func PhoneMasking(phoneNumber string) string {
	result := ""
	if phoneNumber != "" {
		remainNum := regexp.MustCompile("[^0-9]")
		phoneNumber = remainNum.ReplaceAllString(phoneNumber, "")
		re := regexp.MustCompile(`(\d{3})(\d+)(\d{4})`)
		subStr := re.FindStringSubmatch(phoneNumber)
		if len(subStr) != 0 && len(subStr) > 3 {
			maskingStr := strings.Repeat("*", len(subStr[2]))
			result = subStr[1] + "-" + maskingStr + "-" + subStr[3]
		}
	}
	return result
}
func StrToFloatStr(str string) string {
	v, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return "0.0"
	}
	if strings.Contains(str, ".") {
		return fmt.Sprintf("%v", v)
	}

	return fmt.Sprintf("%.1f", v)
}
func SliceToStr(input any) string {
	if input == nil {
		return ""
	}
	if reflect.TypeOf(input).Kind() == reflect.String {
		return input.(string)
	} else if reflect.TypeOf(input).Kind() == reflect.Slice {
		return strings.Join(input.([]string), ",")
	}
	return ""
}

// ConvertToCurlyBracesPath converts a URL path with colon-prefixed parameters
// (e.g., "/user/:id") to a format with parameters wrapped in curly braces
// (e.g., "/user/{id}").
func ConvertToCurlyBracesPath(path string) string {
	re := regexp.MustCompile(`:([a-zA-Z0-9_]+)`)
	return re.ReplaceAllString(path, `{$1}`)
}
