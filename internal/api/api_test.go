package api

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// server records the request in got and responds with status and body.
func server(t *testing.T, status int, body string) (c *Client, got *string) {
	got = new(string)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*got = strings.TrimSpace(r.Method + " " + r.RequestURI + " " + string(b))
		if r.Header.Get("Authorization") != "secret" {
			t.Error("credentials were not sent")
		}
		if status == http.StatusMovedPermanently {
			w.Header().Set("Location", "/other")
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return &Client{URL: s.URL + "/", Auth: "secret"}, got
}

func TestRequest(t *testing.T) {
	c, got := server(t, 200, `{"data":null}`)
	for _, tt := range []struct {
		method string
		params any
		want   string
	}{
		{"GET", nil, "GET /api2/json/a/1%25"},
		{"GET", map[string]any{"b": 1, "a": "x y"}, "GET /api2/json/a/1%25?a=x+y&b=1"},
		{"DELETE", map[string]any{"a": true}, "DELETE /api2/json/a/1%25?a=true"},
		{"POST", nil, "POST /api2/json/a/1%25 {}"},
		{"PUT", map[string]any{"a": []string{}}, `PUT /api2/json/a/1%25 {"a":[]}`},
	} {
		if err := c.Do(t.Context(), tt.method, []any{"a", "1%"}, tt.params, nil); err != nil || *got != tt.want {
			t.Errorf("%s, %v\nwant request: %s", *got, err, tt.want)
		}
	}
}

// Values that would call a different API are not sent.
func TestRejectedRequest(t *testing.T) {
	c, got := server(t, 200, `{"data":null}`)
	for _, v := range []string{"", ".", "..", "a/b"} {
		if err := c.Do(t.Context(), "DELETE", []any{"nodes", v}, nil, nil); err == nil || *got != "" {
			t.Errorf("request was sent with %q in the path", v)
		}
	}
	for _, v := range []any{"", nil, []int{1}} {
		if err := c.Do(t.Context(), "DELETE", []any{"a"}, map[string]any{"p": v}, nil); err == nil || *got != "" {
			t.Errorf("request was sent with %v as a parameter", v)
		}
	}
}

func TestError(t *testing.T) {
	for _, tt := range []struct {
		status     int
		body, want string
	}{
		{400, `{"data":null,"errors":{"vmid":"bad\n"}}`, "POST /a: 400 Bad Request: vmid: bad"},
		{403, `{"data":null,"message":"denied\n"}`, "POST /a: 403 denied"},
		{400, "no such datastore", "POST /a: 400 no such datastore"}, // PBS format
		{502, "", "POST /a: 502 Bad Gateway"},
		{301, "", "POST /a: 301 Moved Permanently"},
	} {
		c, _ := server(t, tt.status, tt.body)
		err := c.Do(t.Context(), "POST", []any{"a"}, nil, nil)
		var e *Error
		if !errors.As(err, &e) || e.StatusCode != tt.status || e.Error() != tt.want {
			t.Errorf("%v\nwant error: %s", err, tt.want)
		}
	}
}

func TestResponseError(t *testing.T) {
	for _, body := range []string{"<html>", `{"data":"text"}`} {
		c, _ := server(t, 200, body)
		var out struct{}
		var e *ResponseError
		if err := c.Do(t.Context(), "POST", []any{"a"}, nil, &out); !errors.As(err, &e) {
			t.Errorf("%s: %v", body, err)
		}
	}
}

func TestNoData(t *testing.T) {
	c, _ := server(t, 200, `{}`)
	out := "old value"
	if err := c.Do(t.Context(), "POST", []any{"a"}, nil, &out); err != nil || out != "" {
		t.Error(out, err)
	}
}

func TestCall(t *testing.T) {
	c, got := server(t, 200, `{"data":[1]}`)
	out, err := Call[[]int](t.Context(), c, "GET /a/{b}/c/{d}", nil, "x", 2)
	if err != nil || len(out) != 1 || *got != "GET /api2/json/a/x/c/2" {
		t.Error(*got, out, err)
	}
	*got = ""
	for _, args := range [][]any{{"x"}, {"x", 2, 3}} {
		if _, err := Call[[]int](t.Context(), c, "GET /a/{b}/c/{d}", nil, args...); err == nil || *got != "" {
			t.Errorf("request was sent with path values %v", args)
		}
	}
}
