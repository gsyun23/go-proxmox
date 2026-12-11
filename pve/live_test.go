package pve

import (
	"crypto/tls"
	"encoding/json/v2"
	"net/http"
	"os"
	"testing"
)

// TestLive checks that the responses of a real PVE server match the structs. It only reads and changes nothing.
// It fails if a response has a field that is not in the struct or a value of a different type.
//
//	PVE_URL=https://pve1:8006 PVE_TOKEN='root@pam!sdk=SECRET' go test ./pve -run Live -v
//
// Add PVE_INSECURE=1 to skip verification of the server's certificate.
func TestLive(t *testing.T) {
	address, token := os.Getenv("PVE_URL"), os.Getenv("PVE_TOKEN")
	if address == "" || token == "" {
		t.Skip("PVE_URL and PVE_TOKEN are not set")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: os.Getenv("PVE_INSECURE") == "1"}
	c := NewClient(address, token, WithHTTPClient(&http.Client{Transport: transport}))
	c.api.JSON = json.JoinOptions(c.api.JSON, json.RejectUnknownMembers(true))

	ctx := t.Context()
	check := func(what string, count int, err error) {
		if err != nil {
			t.Error(what, err)
		} else {
			t.Log(what, "ok, count:", count)
		}
	}
	nodes, err := c.Node.List(ctx)
	check("nodes", len(nodes), err)
	for _, n := range nodes {
		if n.Status != "online" {
			continue
		}
		_, err := c.Node.Status(ctx, n.Name)
		check(n.Name+" status", 1, err)
		storages, err := c.Storage.List(ctx, n.Name)
		check(n.Name+" storages", len(storages), err)
		for _, s := range storages {
			if s.Active {
				volumes, err := c.Storage.Content(ctx, n.Name, s.Name, ContentParams{})
				check(n.Name+" "+s.Name+" volumes", len(volumes), err)
			}
		}
		vms, err := c.VM.List(ctx, n.Name)
		check(n.Name+" VMs", len(vms), err)
		for _, vm := range vms {
			_, err := c.VM.Status(ctx, n.Name, vm.ID)
			check(vm.Name+" status", 1, err)
			_, err = c.VM.Config(ctx, n.Name, vm.ID)
			check(vm.Name+" config", 1, err)
			snapshots, err := c.VM.Snapshots(ctx, n.Name, vm.ID)
			check(vm.Name+" snapshots", len(snapshots), err)
		}
	}
}
