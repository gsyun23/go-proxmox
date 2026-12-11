// Package pbs is a client for the Proxmox Backup Server (PBS) API.
//
// Comments and response types follow the official source code. "Upstream" in a comment is the official code
// it is based on. The exact versions are listed in README.md.
package pbs

import (
	"context"
	"net/http"
	"strings"

	"github.com/gsyun97/go-proxmox/internal/api"
)

// Error means that PBS rejected the request or failed to handle it.
type Error = api.Error

// ResponseError means that PBS handled the request, but the response could not be read.
// The request succeeded, so repeating it may apply it twice.
type ResponseError = api.ResponseError

// Client calls the PBS API. It is safe for concurrent use.
type Client struct {
	Datastore *DatastoreService

	api *api.Client
}

// Option configures a Client.
type Option func(*api.Client)

// WithHTTPClient sends requests with h. Use it to change how certificates are verified or to set a timeout.
func WithHTTPClient(h *http.Client) Option {
	return func(c *api.Client) { c.HTTP = h }
}

// NewClient returns a client that authenticates with an API token.
// The address looks like https://pbs1:8007 and the token like root@pam!sdk:SECRET.
func NewClient(address, token string, options ...Option) *Client {
	c := &Client{api: &api.Client{URL: address, Auth: "PBSAPIToken=" + token}}
	for _, o := range options {
		o(c.api)
	}
	c.Datastore = &DatastoreService{c.api}
	return c
}

// Call calls an API that has no method in this package yet, and stores the response in result.
// The path looks like /admin/datastore/store1/groups. params and result may be nil.
func (c *Client) Call(ctx context.Context, method, path string, params map[string]any, result any) error {
	var parts []any
	for s := range strings.SplitSeq(strings.Trim(path, "/"), "/") {
		parts = append(parts, s)
	}
	return c.api.Do(ctx, method, parts, params, result)
}
