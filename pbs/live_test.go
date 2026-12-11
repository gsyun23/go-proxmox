package pbs

import (
	"crypto/tls"
	"encoding/json/v2"
	"net/http"
	"os"
	"testing"
)

// TestLive checks that the responses of a real PBS server match the structs. It only reads and changes nothing.
// It fails if a response has a field that is not in the struct or a value of a different type.
//
//	PBS_URL=https://pbs1:8007 PBS_TOKEN='root@pam!sdk:SECRET' go test ./pbs -run Live -v
//
// Add PBS_INSECURE=1 to skip verification of the server's certificate.
func TestLive(t *testing.T) {
	address, token := os.Getenv("PBS_URL"), os.Getenv("PBS_TOKEN")
	if address == "" || token == "" {
		t.Skip("PBS_URL and PBS_TOKEN are not set")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: os.Getenv("PBS_INSECURE") == "1"}
	c := NewClient(address, token, WithHTTPClient(&http.Client{Transport: transport}))
	c.api.JSON = json.RejectUnknownMembers(true)

	ctx := t.Context()
	stores, err := c.Datastore.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range stores {
		if _, err := c.Datastore.Status(ctx, s.Name, StatusParams{Verbose: true}); err != nil {
			t.Error(s.Name, err)
		}
		snapshots, err := c.Datastore.Snapshots(ctx, s.Name, SnapshotsParams{})
		if err != nil {
			t.Error(s.Name, err)
		}
		t.Log(s.Name, "snapshots:", len(snapshots))
	}
}
