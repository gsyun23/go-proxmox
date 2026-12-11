// Package api sends HTTP requests to PVE and PBS and reads their responses.
package api

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// Client communicates with a single server.
type Client struct {
	URL  string       // Address, such as https://pve1:8006
	Auth string       // Value of the Authorization header
	JSON json.Options // Options for converting parameters and responses to and from JSON
	HTTP *http.Client
}

// Error means that the server rejected the request or failed to process it.
type Error struct {
	Method, Path string
	StatusCode   int
	// Message is the reason given by the server.
	Message string
	// Params maps the name of each invalid parameter to the reason it is invalid.
	Params map[string]string
}

func (e *Error) Error() string {
	s := fmt.Sprintf("%s %s: %d %s", e.Method, e.Path, e.StatusCode, e.Message)
	for _, name := range slices.Sorted(maps.Keys(e.Params)) {
		s += fmt.Sprintf(": %s: %s", name, strings.TrimSpace(e.Params[name]))
	}
	return s
}

// ResponseError means that the server processed the request, but its response could not be read.
// Since the request succeeded, do not resend requests such as creating a VM.
type ResponseError struct {
	Method, Path string
	Err          error
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("%s %s: request succeeded, but the response could not be read: %v", e.Method, e.Path, e.Err)
}

func (e *ResponseError) Unwrap() error { return e.Err }

// Call calls an API and returns the data of the response.
//
// route is a method and a path, such as "GET /nodes/{node}/qemu". Each {name} in the path is replaced by a value
// of args, in order.
// params is a struct that holds the parameters, or nil if there are none.
//
// internal/openapi reads the calls to this function to generate the OpenAPI documents.
func Call[T any](ctx context.Context, c *Client, route string, params any, args ...any) (T, error) {
	var out T
	method, path, _ := strings.Cut(route, " ")
	var parts []any
	for s := range strings.SplitSeq(strings.Trim(path, "/"), "/") {
		if strings.HasPrefix(s, "{") {
			if len(args) == 0 {
				return out, fmt.Errorf("%s: missing value for %s", route, s)
			}
			parts = append(parts, args[0])
			args = args[1:]
		} else {
			parts = append(parts, s)
		}
	}
	if len(args) > 0 {
		return out, fmt.Errorf("%s: too many path values: %v", route, args)
	}
	err := c.Do(ctx, method, parts, params, &out)
	return out, err
}

// Do calls an API and stores the data of the response in the value pointed to by result.
//
// path is the path split by slashes, such as "nodes", node, "qemu".
// params is a struct or map that holds the parameters, or nil if there are none.
// result is nil if the response is not needed.
func (c *Client) Do(ctx context.Context, method string, path []any, params, result any) error {
	p, err := join(path)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, p, err)
	}
	req, err := c.request(ctx, method, p, params)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, p, err)
	}
	// Do not follow redirects. net/http may change a DELETE to a GET when it follows a redirect,
	// which would report something as deleted when it was not.
	h := *cmp.Or(c.HTTP, http.DefaultClient)
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := h.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, p, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return newError(method, p, resp, body)
	}
	if err == nil && result != nil {
		var r struct {
			Data jsontext.Value `json:"data"`
		}
		// PVE responses may contain invalid UTF-8.
		if err = json.Unmarshal(body, &r, jsontext.AllowInvalidUTF8(true)); err == nil {
			err = json.Unmarshal(orNull(r.Data), result, c.JSON, jsontext.AllowInvalidUTF8(true))
		}
	}
	if err != nil {
		return &ResponseError{Method: method, Path: p, Err: err}
	}
	return nil
}

// orNull treats missing data in a response as null.
func orNull(data jsontext.Value) jsontext.Value {
	if data == nil {
		return jsontext.Value("null")
	}
	return data
}

func (c *Client) request(ctx context.Context, method, path string, params any) (*http.Request, error) {
	if params == nil {
		params = map[string]any{}
	}
	body, err := json.Marshal(params, c.JSON)
	if err != nil {
		return nil, err
	}
	target := strings.TrimRight(c.URL, "/") + "/api2/json" + path
	var req *http.Request
	if method == http.MethodGet || method == http.MethodDelete {
		q, err := query(body)
		if err != nil {
			return nil, err
		}
		req, err = http.NewRequestWithContext(ctx, method, target+q, nil)
		if err != nil {
			return nil, err
		}
	} else {
		// Send JSON instead of a form, because PVE treats empty form values as not sent.
		req, err = http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", c.Auth)
	return req, nil
}

// query converts a JSON object to a URL query string.
func query(object []byte) (string, error) {
	var params map[string]jsontext.Value
	if err := json.Unmarshal(object, &params); err != nil {
		return "", err
	}
	out := url.Values{}
	for name, value := range params {
		s := string(value)
		switch value.Kind() {
		case '"':
			if err := json.Unmarshal(value, &s); err != nil {
				return "", err
			}
		case '{', '[', 'n':
			return "", fmt.Errorf("parameter %s: value cannot be used in a URL: %s", name, value)
		}
		// PVE treats empty values in a URL as not sent.
		if s == "" {
			return "", fmt.Errorf("parameter %s: empty value cannot be used in a URL", name)
		}
		out.Set(name, s)
	}
	if len(out) == 0 {
		return "", nil
	}
	return "?" + out.Encode(), nil
}

// join builds a path such as /nodes/pve1/qemu from its parts.
func join(path []any) (string, error) {
	var out string
	var err error
	for _, v := range path {
		s := fmt.Sprint(v)
		out += "/" + url.PathEscape(s)
		// PVE also treats %2F as a path separator, so sending such a value would call a different API.
		if s == "" || s == "." || s == ".." || strings.Contains(s, "/") {
			err = errors.Join(err, fmt.Errorf("invalid path value: %q", s))
		}
	}
	return out, err
}

func newError(method, path string, resp *http.Response, body []byte) *Error {
	e := &Error{Method: method, Path: path, StatusCode: resp.StatusCode}
	var r struct {
		Message any            `json:"message"`
		Errors  map[string]any `json:"errors"`
	}
	if json.Unmarshal(body, &r, jsontext.AllowInvalidUTF8(true)) == nil {
		// PVE gives the reason in the JSON body and the HTTP status line.
		e.Message, _ = r.Message.(string)
		for name, reason := range r.Errors {
			if e.Params == nil {
				e.Params = map[string]string{}
			}
			e.Params[name] = fmt.Sprint(reason)
		}
	} else if len(body) < 1000 {
		// PBS gives the reason as plain text in the body.
		e.Message = string(body)
	}
	_, reason, _ := strings.Cut(resp.Status, " ")
	e.Message = cmp.Or(strings.TrimSpace(e.Message), reason)
	return e
}
