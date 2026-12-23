package server

import (
	"fmt"
	"bytes"
	"net/http"
	"io"
	// "encoding/json"
)

type RequestObj struct {
	Method string
	URL    string
	Body   []byte
	ContentType string
}

func(sesh *Session) restApiHandler(restChan <-chan RequestObj) {
	for {

		select {

			case <-sesh.SeshContext.Done():
				return

			case req, ok := <-restChan:
				if !ok {
					sesh.SendLogEvent("info", "RestAPI: Rest Channel Closed")
					return
				}

				

		}

	}
}

//--------------------------------------------------------------------------------

func (sesh *Session) SendRequest(method, urlStr, contentType string, body []byte) (response []byte, err error) {
	newReq, err := http.NewRequest(method, urlStr, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	newReq.Header.Set("authorization", sesh.Token)
	newReq.Header.Set("Content-Type", contentType)
	newReq.Header.Set("User-Agent", sesh.UserAgent)
	
	resp, err := http.DefaultClient.Do(newReq)
	if err != nil {
		return nil, err
	}

	defer func() {
		err2 := resp.Body.Close()
		if err2 != nil {
			sesh.SendLogEvent("info", "RestAPI.SendRequest: error closing resp body")
		}
	}()

	response, err = io.ReadAll(resp.Body)
	if err != nil {
		sesh.SendLogEvent("info", fmt.Sprintf("RestAPI.SendRequest: error reading resp body %v", err))
		return nil, err
	}

	return response, nil
}


//--------------------------------------------------------------------------------
//     Response Handler
//--------------------------------------------------------------------------------
func (sesh *Session) responseHandler(resp []byte) {

}

//-----------------------------------------------------------------------------
//     Rate Limit
//-----------------------------------------------------------------------------
//     Header Values
// X-RateLimit-Limit - The number of requests that can be made
// X-RateLimit-Remaining - The number of remaining requests that can be made
// X-RateLimit-Reset - Epoch time (seconds since 00:00:00 UTC on January 1, 1970) at which the rate limit resets
// X-RateLimit-Reset-After - Total time (in seconds) of when the current rate limit bucket will reset. Can have decimals to match previous millisecond ratelimit precision
// X-RateLimit-Bucket - A unique string denoting the rate limit being encountered (non-inclusive of top-level resources in the path)
// X-RateLimit-Global - Returned only on HTTP 429 responses if the rate limit encountered is the global rate limit (not per-route)
// X-RateLimit-Scope - Returned only on HTTP 429 responses. Value can be user (per bot or user limit), global (per bot or user global limit), or shared (per resource limit)



// type APIErrorMessage struct {
// 	Code    int    `json:"code"`
// 	Message string `json:"message"`
// }

// type RESTError struct {
// 	Request      *http.Request
// 	Response     *http.Response
// 	ResponseBody []byte

// 	Message *APIErrorMessage // Message may be nil.
// }

// // newRestError returns a new REST API error.
// func newRestError(req *http.Request, resp *http.Response, body []byte) *RESTError {
// 	restErr := &RESTError{
// 		Request:      req,
// 		Response:     resp,
// 		ResponseBody: body,
// 	}

// 	// Attempt to decode the error and assume no message was provided if it fails
// 	var msg *APIErrorMessage
// 	err := json.Unmarshal(body, &msg)
// 	if err == nil {
// 		restErr.Message = msg
// 	}

// 	return restErr
// }

// // Error returns a Rest API Error with its status code and body.
// func (r RESTError) Error() string {
// 	return "HTTP " + r.Response.Status + ", " + string(r.ResponseBody)
// }

// // RequestConfig is an HTTP request configuration.
// type RequestConfig struct {
// 	Request			*http.Request
// 	RateLimitRetry 	bool
// 	MaxRestRetries	int
// 	RestClient		*http.Client
// }

// // newRequestConfig returns a new HTTP request configuration based on parameters in Session.
// func newRequestConfig(s *Session, req *http.Request) *RequestConfig {
// 	return &RequestConfig{
// 		RateLimitRetry: s.RateLimitRetry,
// 		MaxRestRetries:	s.MaxRestRetries,
// 		RestClient:	    s.RestClient,
// 		Request:		req,
// 	}
// }

// // RequestOption is a function which mutates request configuration.
// // It can be supplied as an argument to any REST method.
// type RequestOption func(cfg *RequestConfig)

// // WithClient changes the HTTP client used for the request.
// func WithClient(client *http.Client) RequestOption {
// 	return func(cfg *RequestConfig) {
// 		if client != nil {
// 			cfg.RestClient = client
// 		}
// 	}
// }

// // WithRetryOnRatelimit controls whether session will retry the request on rate limit.
// func WithRetryOnRatelimit(retry bool) RequestOption {
// 	return func(cfg *RequestConfig) {
// 		cfg.RateLimitRetry = retry
// 	}
// }

// // WithRestRetries changes maximum amount of retries if request fails.
// func WithRestRetries(max int) RequestOption {
// 	return func(cfg *RequestConfig) {
// 		cfg.MaxRestRetries = max
// 	}
// }

// // WithHeader sets a header in the request.
// func WithHeader(key, value string) RequestOption {
// 	return func(cfg *RequestConfig) {
// 		cfg.Request.Header.Set(key, value)
// 	}
// }

// // WithAuditLogReason changes audit log reason associated with the request.
// func WithAuditLogReason(reason string) RequestOption {
// 	return WithHeader("X-Audit-Log-Reason", reason)
// }

// // WithLocale changes accepted locale of the request.
// func WithLocale(locale Locale) RequestOption {
// 	return WithHeader("X-Discord-Locale", string(locale))
// }

// // WithContext changes context of the request.
// func WithContext(ctx context.Context) RequestOption {
// 	return func(cfg *RequestConfig) {
// 		cfg.Request = cfg.Request.WithContext(ctx)
// 	}
// }

// // RequestWithLockedBucket makes a request using a bucket that's already been locked
// func (s *Session) RequestWithLockedBucket(method, urlStr, contentType string, b []byte, bucket *Bucket, sequence int, options ...RequestOption) (response []byte, err error) {
// 	if s.Debug {
// 		log.Printf("API REQUEST %8s :: %s\n", method, urlStr)
// 		log.Printf("API REQUEST  PAYLOAD :: [%s]\n", string(b))
// 	}

// 	req, err := http.NewRequest(method, urlStr, bytes.NewBuffer(b))
// 	if err != nil {
// 		bucket.Release(nil)
// 		return
// 	}

// 	// Not used on initial login..
// 	// TODO: Verify if a login, otherwise complain about no-token
// 	if s.Token != "" {
// 		req.Header.Set("authorization", s.Token)
// 	}

// 	// Discord's API returns a 400 Bad Request is Content-Type is set, but the
// 	// request body is empty.
// 	if b != nil {
// 		req.Header.Set("Content-Type", contentType)
// 	}

// 	// TODO: Make a configurable static variable.
// 	req.Header.Set("User-Agent", s.UserAgent)

// 	cfg := newRequestConfig(s, req)
// 	for _, opt := range options {
// 		opt(cfg)
// 	}
// 	req = cfg.Request

// 	if s.Debug {
// 		for k, v := range req.Header {
// 			log.Printf("API REQUEST   HEADER :: [%s] = %+v\n", k, v)
// 		}
// 	}

// 	resp, err := cfg.Client.Do(req)
// 	if err != nil {
// 		bucket.Release(nil)
// 		return
// 	}
// 	defer func() {
// 		err2 := resp.Body.Close()
// 		if s.Debug && err2 != nil {
// 			log.Println("error closing resp body")
// 		}
// 	}()

// 	err = bucket.Release(resp.Header)
// 	if err != nil {
// 		return
// 	}

// 	response, err = ioutil.ReadAll(resp.Body)
// 	if err != nil {
// 		return
// 	}

// 	if s.Debug {

// 		log.Printf("API RESPONSE  STATUS :: %s\n", resp.Status)
// 		for k, v := range resp.Header {
// 			log.Printf("API RESPONSE  HEADER :: [%s] = %+v\n", k, v)
// 		}
// 		log.Printf("API RESPONSE    BODY :: [%s]\n\n\n", response)
// 	}

// 	switch resp.StatusCode {
// 	case http.StatusOK:
// 	case http.StatusCreated:
// 	case http.StatusNoContent:
// 	case http.StatusInternalServerError:
// 		fallthrough
// 	case http.StatusServiceUnavailable:
// 		fallthrough
// 	case http.StatusGatewayTimeout:
// 		fallthrough
// 	case http.StatusBadGateway:
// 		// Retry sending request if possible
// 		if sequence < cfg.MaxRestRetries {

// 			s.log(LogInformational, "%s Failed (%s), Retrying...", urlStr, resp.Status)
// 			response, err = s.RequestWithLockedBucket(method, urlStr, contentType, b, s.Ratelimiter.LockBucketObject(bucket), sequence+1, options...)
// 		} else {
// 			err = fmt.Errorf("Exceeded Max retries HTTP %s, %s", resp.Status, response)
// 		}
// 	case http.StatusTooManyRequests:
// 		rl := TooManyRequests{}
// 		err = Unmarshal(response, &rl)
// 		if err != nil {
// 			s.log(LogError, "rate limit unmarshal error, %s", err)
// 			return
// 		}

// 		if cfg.ShouldRetryOnRateLimit {
// 			s.log(LogInformational, "Rate Limiting %s, retry in %v", urlStr, rl.RetryAfter)
// 			s.handleEvent(rateLimitEventType, &RateLimit{TooManyRequests: &rl, URL: urlStr})

// 			time.Sleep(rl.RetryAfter)
// 			// we can make the above smarter
// 			// this method can cause longer delays than required

// 			response, err = s.RequestWithLockedBucket(method, urlStr, contentType, b, s.Ratelimiter.LockBucketObject(bucket), sequence, options...)
// 		} else {
// 			err = &RateLimitError{&RateLimit{TooManyRequests: &rl, URL: urlStr}}
// 		}
// 	case http.StatusUnauthorized:
// 		if strings.Index(s.Token, "Bot ") != 0 {
// 			s.log(LogInformational, ErrUnauthorized.Error())
// 			err = ErrUnauthorized
// 		}
// 		fallthrough
// 	default: // Error condition
// 		err = newRestError(req, resp, response)
// 	}

// 	return
// }

// func unmarshal(data []byte, v interface{}) error {
// 	err := Unmarshal(data, v)
// 	if err != nil {
// 		return fmt.Errorf("%w: %s", ErrJSONUnmarshal, err)
// 	}

// 	return nil
// }