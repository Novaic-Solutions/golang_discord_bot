package server

import (
	//"fmt"
	"net/http"
	"encoding/json"
)

type APIErrorMessage struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type RESTError struct {
	Request      *http.Request
	Response     *http.Response
	ResponseBody []byte

	Message *APIErrorMessage // Message may be nil.
}

// newRestError returns a new REST API error.
func newRestError(req *http.Request, resp *http.Response, body []byte) *RESTError {
	restErr := &RESTError{
		Request:      req,
		Response:     resp,
		ResponseBody: body,
	}

	// Attempt to decode the error and assume no message was provided if it fails
	var msg *APIErrorMessage
	err := json.Unmarshal(body, &msg)
	if err == nil {
		restErr.Message = msg
	}

	return restErr
}

// Error returns a Rest API Error with its status code and body.
func (r RESTError) Error() string {
	return "HTTP " + r.Response.Status + ", " + string(r.ResponseBody)
}

// RequestConfig is an HTTP request configuration.
type RequestConfig struct {
	Request			*http.Request
	RateLimitRetry 	bool
	MaxRestRetries	int
	RestClient		*http.Client
}

// newRequestConfig returns a new HTTP request configuration based on parameters in Session.
func newRequestConfig(s *Session, req *http.Request) *RequestConfig {
	return &RequestConfig{
		RateLimitRetry: s.RateLimitRetry,
		MaxRestRetries:	s.MaxRestRetries,
		RestClient:	    s.RestClient,
		Request:		req,
	}
}