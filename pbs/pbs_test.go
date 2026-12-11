package pbs

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func server(t *testing.T, data string) (c *Client, got *string) {
	got = new(string)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = r.Method + " " + strings.TrimPrefix(r.RequestURI, "/api2/json")
		if a := r.Header.Get("Authorization"); a != "PBSAPIToken=root@pam!sdk:secret" {
			t.Error("wrong credentials:", a)
		}
		io.WriteString(w, `{"data":`+data+`}`)
	}))
	t.Cleanup(s.Close)
	return NewClient(s.URL, "root@pam!sdk:secret"), got
}

func check(t *testing.T, got *string, request string, v, want any, err error) {
	t.Helper()
	if err != nil || *got != request || !reflect.DeepEqual(v, want) {
		t.Errorf("%s\n%+v, %v\nwant: %s\n%+v", *got, v, err, request, want)
	}
}

func TestDatastore(t *testing.T) {
	c, got := server(t, `[{"store":"s1","mount-status":"nonremovable","backend-type":"filesystem"}]`)
	list, err := c.Datastore.List(t.Context())
	check(t, got, "GET /admin/datastore", list, []Datastore{{Name: "s1", MountStatus: "nonremovable", BackendType: "filesystem"}}, err)

	c, got = server(t, `{"total":10,"counts":{"vm":{"groups":1,"snapshots":2},"ct":null},"gc-status":{"disk-bytes":5}}`)
	status, err := c.Datastore.Status(t.Context(), "s1", StatusParams{Verbose: true})
	check(t, got, "GET /admin/datastore/s1/status?verbose=true", status,
		DatastoreStatus{Total: 10, Counts: &Counts{VM: TypeCounts{1, 2}}, GCStatus: &GCStatus{DiskBytes: 5}}, err)

	c, got = server(t, `[{"backup-type":"vm","backup-id":"100","backup-time":7,"files":[{"filename":"a","crypt-mode":"none"}],"protected":true}]`)
	snapshots, err := c.Datastore.Snapshots(t.Context(), "s1", SnapshotsParams{Namespace: "a/b", ID: "100"})
	check(t, got, "GET /admin/datastore/s1/snapshots?backup-id=100&ns=a%2Fb", snapshots,
		[]Snapshot{{Type: "vm", ID: "100", Time: 7, Protected: true, Files: []File{{Name: "a", CryptMode: "none"}}}}, err)

	c, got = server(t, `3`)
	var n int
	err = c.Call(t.Context(), "GET", "/admin/datastore/s1/x", map[string]any{"a": true}, &n)
	check(t, got, "GET /admin/datastore/s1/x?a=true", n, 3, err)
}
