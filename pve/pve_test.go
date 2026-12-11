package pve

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// server returns a client connected to a server that records the request in got and responds with data.
func server(t *testing.T, data string) (c *Client, got *string) {
	got = new(string)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*got = strings.TrimSpace(r.Method + " " + strings.TrimPrefix(r.RequestURI, "/api2/json") + " " + string(b))
		if a := r.Header.Get("Authorization"); a != "PVEAPIToken=root@pam!sdk=secret" {
			t.Error("wrong credentials:", a)
		}
		io.WriteString(w, `{"data":`+data+`}`)
	}))
	t.Cleanup(s.Close)
	return NewClient(s.URL, "root@pam!sdk=secret"), got
}

// Checks that each function sends the correct request and returns the task ID.
func TestTasks(t *testing.T) {
	c, got := server(t, `"UPID:x"`)
	ctx := t.Context()
	yes, no := true, false
	const n, id = "pve1", 100
	for _, tt := range []struct {
		call func(*VMService) (string, error)
		want string
	}{
		{func(s *VMService) (string, error) { return s.Start(ctx, n, id) }, "POST /nodes/pve1/qemu/100/status/start {}"},
		{func(s *VMService) (string, error) { return s.Stop(ctx, n, id) }, "POST /nodes/pve1/qemu/100/status/stop {}"},
		{func(s *VMService) (string, error) { return s.Reboot(ctx, n, id) }, "POST /nodes/pve1/qemu/100/status/reboot {}"},
		{func(s *VMService) (string, error) {
			return s.Shutdown(ctx, n, id, VMShutdown{Timeout: 60, ForceStop: true})
		},
			`POST /nodes/pve1/qemu/100/status/shutdown {"timeout":60,"forceStop":1}`},
		{func(s *VMService) (string, error) { return s.Delete(ctx, n, id, VMDelete{}) }, "DELETE /nodes/pve1/qemu/100"},
		{func(s *VMService) (string, error) { return s.Delete(ctx, n, id, VMDelete{Purge: true}) }, "DELETE /nodes/pve1/qemu/100?purge=1"},
		{func(s *VMService) (string, error) { return s.Clone(ctx, n, id, VMClone{NewID: 101, Full: true}) },
			`POST /nodes/pve1/qemu/100/clone {"newid":101,"full":1}`},
		{func(s *VMService) (string, error) {
			return s.Migrate(ctx, n, id, VMMigrate{Target: "pve2", Online: true, WithLocalDisks: true})
		}, `POST /nodes/pve1/qemu/100/migrate {"target":"pve2","online":1,"with-local-disks":1}`},
		{func(s *VMService) (string, error) {
			return s.CreateSnapshot(ctx, n, id, SnapshotCreate{Name: "s1", VMState: true})
		},
			`POST /nodes/pve1/qemu/100/snapshot {"snapname":"s1","vmstate":1}`},
		{func(s *VMService) (string, error) { return s.DeleteSnapshot(ctx, n, id, "s1") }, "DELETE /nodes/pve1/qemu/100/snapshot/s1"},
		{func(s *VMService) (string, error) { return s.RollbackSnapshot(ctx, n, id, "s1") }, "POST /nodes/pve1/qemu/100/snapshot/s1/rollback {}"},
		{func(s *VMService) (string, error) {
			return s.Create(ctx, n, VMCreate{ID: id, Start: true, VMConfig: VMConfig{
				Name: "web", Cores: 2, OnBoot: &no, Template: &yes, Options: map[string]string{"net0": "virtio,bridge=vmbr0"}}})
		}, `POST /nodes/pve1/qemu {"vmid":100,"start":1,"name":"web","cores":2,"onboot":0,"template":1,"net0":"virtio,bridge=vmbr0"}`},
		{func(s *VMService) (string, error) {
			return s.Update(ctx, n, id, VMUpdate{Delete: "net1", VMConfig: VMConfig{Memory: "4096"}})
		}, `POST /nodes/pve1/qemu/100/config {"delete":"net1","memory":"4096"}`},
	} {
		if upid, err := tt.call(c.VM); err != nil || upid != "UPID:x" || *got != tt.want {
			t.Errorf("%s, %s, %v\nwant request: %s", *got, upid, err, tt.want)
		}
	}
}

// Reads lists and statuses. Like PVE, the responses send numbers as strings, and true and false as 1 and 0.
func TestReads(t *testing.T) {
	for _, tt := range []struct {
		call           func(context.Context, *Client) (any, error)
		request, reply string
		want           any
	}{
		{func(ctx context.Context, c *Client) (any, error) { return c.VM.List(ctx, "pve1") }, "GET /nodes/pve1/qemu",
			`[{"vmid":"100","name":123,"status":"running","template":1,"cpu":"0.5","maxmem":1.5e+15,"lock":null}]`,
			[]VM{{ID: 100, Name: "123", Status: "running", Template: true, CPU: 0.5, MaxMem: 1500000000000000}}},
		{func(ctx context.Context, c *Client) (any, error) { return c.VM.Status(ctx, "pve1", 100) }, "GET /nodes/pve1/qemu/100/status/current",
			`{"vmid":100,"ha":{"managed":0},"nics":{"tap100i0":{"netin":1,"netout":"2"}},"blockstat":{"scsi0":{"rd_bytes":1}}}`,
			VMStatus{VM: VM{ID: 100}, NICs: map[string]VMNIC{"tap100i0": {1, 2}}, BlockStat: []byte(`{"scsi0":{"rd_bytes":1}}`)}},
		{func(ctx context.Context, c *Client) (any, error) { return c.VM.Config(ctx, "pve1", 100) }, "GET /nodes/pve1/qemu/100/config",
			`{"name":"web","cores":"2","onboot":0,"digest":"d","net0":"virtio","balloon":0,"new":{"a":1}}`,
			VMConfig{Name: "web", Cores: 2, OnBoot: new(false), Digest: "d", Options: map[string]string{"net0": "virtio", "balloon": "0", "new": `{"a":1}`}}},
		{func(ctx context.Context, c *Client) (any, error) { return c.VM.Snapshots(ctx, "pve1", 100) }, "GET /nodes/pve1/qemu/100/snapshot",
			`[{"name":"s1","snaptime":5,"vmstate":1},{"name":"current","running":1}]`,
			[]Snapshot{{Name: "s1", Created: 5, VMState: true}, {Name: "current", Running: true}}},
		{func(ctx context.Context, c *Client) (any, error) { return c.Node.List(ctx) }, "GET /nodes",
			`[{"node":"pve1","status":"online","maxcpu":8}]`, []Node{{Name: "pve1", Status: "online", MaxCPU: 8}}},
		{func(ctx context.Context, c *Client) (any, error) { return c.Node.Status(ctx, "pve1") }, "GET /nodes/pve1/status",
			`{"loadavg":["0.10","0.20","0.30"],"cpuinfo":{"mhz":"2400.0","hvm":"","cores":4},"rootfs":{"avail":7}}`,
			NodeStatus{LoadAvg: []float64{0.1, 0.2, 0.3}, CPUInfo: CPUInfo{MHz: 2400, Cores: 4}, RootFS: NodeRootFS{Avail: 7}}},
		{func(ctx context.Context, c *Client) (any, error) { return c.Storage.List(ctx, "pve1") }, "GET /nodes/pve1/storage",
			`[{"storage":"local","active":1,"total":10}]`, []Storage{{Name: "local", Active: true, Total: 10}}},
		{func(ctx context.Context, c *Client) (any, error) {
			return c.Storage.Content(ctx, "pve1", "local", ContentParams{Content: "iso", VMID: 100})
		}, "GET /nodes/pve1/storage/local/content?content=iso&vmid=100",
			`[{"volid":"local:iso/a.iso","size":3,"verification":{"state":"ok"}}]`,
			[]Volume{{ID: "local:iso/a.iso", Size: 3, Verification: &Verification{State: "ok"}}}},
		{func(ctx context.Context, c *Client) (any, error) {
			var out []int
			err := c.Call(ctx, "GET", "/nodes/pve1/lxc", map[string]any{"a": true}, &out)
			return out, err
		}, "GET /nodes/pve1/lxc?a=1", `["1"]`, []int{1}},
	} {
		c, got := server(t, tt.reply)
		v, err := tt.call(t.Context(), c)
		if err != nil || *got != tt.request || !reflect.DeepEqual(v, tt.want) {
			t.Errorf("%s\n%+v, %v\nwant: %s\n%+v", *got, v, err, tt.request, tt.want)
		}
	}
}

// Values that do not match the type are reported as errors instead of becoming zero.
func TestBadValue(t *testing.T) {
	for _, reply := range []string{`{"vmid":"abc"}`, `{"vmid":1.5}`, `{"template":"?"}`, `{"vmid":{}}`} {
		var vm VM
		if err := json.Unmarshal([]byte(reply), &vm, jsonOptions); err == nil {
			t.Errorf("%s: %+v", reply, vm)
		}
	}
}

// Invalid UTF-8 does not prevent the rest from being read.
func TestInvalidUTF8(t *testing.T) {
	c, _ := server(t, "[{\"vmid\":100,\"name\":\"a\xffb\"},{\"vmid\":101}]")
	vms, err := c.VM.List(t.Context(), "pve1")
	if want := []VM{{ID: 100, Name: "a\ufffdb"}, {ID: 101}}; err != nil || !reflect.DeepEqual(vms, want) {
		t.Error(vms, err)
	}
}
