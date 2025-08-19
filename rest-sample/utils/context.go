package utils

import "context"

type Context struct {
	path               string
	method             string
	clientId           string
	messageId          string
	countryCode        string
	userNo             string
	origin             string
	bestMatchedPattern string
	domain             string
	userCtx            context.Context
}

func NewContext(path string, method string) *Context {
	tc := &Context{
		path:      path,
		method:    method,
		messageId: CreateMessageId(),
	}
	return tc
}

func (c *Context) SetBestMatchedPattern(bestMatchedPattern string) {
	c.bestMatchedPattern = bestMatchedPattern
}
func (c *Context) BestMatchedPattern() string {
	return c.bestMatchedPattern
}
func (c *Context) SetOrigin(origin string) {
	c.origin = origin
}

func (c *Context) Origin() string {
	return c.origin
}

func (c *Context) SetCountryCode(countryCode string) {
	c.countryCode = countryCode
}

func (c *Context) CountryCode() string {
	return c.countryCode
}

func (c *Context) SetClientId(clientId string) {
	c.clientId = clientId
}

func (c *Context) ClientId() string {
	return c.clientId
}

func (c *Context) SetMessageId(messageId string) {
	c.messageId = messageId
}

func (c *Context) MessageId() string {
	return c.messageId
}

func (c *Context) UserContext() context.Context {
	return c.userCtx
}

func (c *Context) SetUserContext(userCtx context.Context) {
	c.userCtx = userCtx
}
