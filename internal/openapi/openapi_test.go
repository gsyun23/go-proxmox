package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const root = "../.."

// Checks that the documents can be generated from the SDK and are valid OpenAPI.
func TestValid(t *testing.T) {
	placeholder := regexp.MustCompile(`{(\w+)}`)
	for _, p := range products {
		files, err := p.generate(root)
		if err != nil {
			t.Fatal(err)
		}
		type schema = map[string]any
		var doc struct {
			Paths map[string]map[string]struct {
				OperationID string `json:"operationId"`
				Summary     string
				Parameters  []struct {
					Name, In, Description string
					Required              bool
				}
			}
			Components struct{ Schemas map[string]schema }
		}
		b := files[filepath.Join(root, "openapi", p.dir+".json")]
		if err := json.Unmarshal(b, &doc, json.MatchCaseInsensitiveNames(true)); err != nil {
			t.Fatal(err)
		}
		ids := map[string]bool{}
		for path, ops := range doc.Paths {
			for method, op := range ops {
				if ids[op.OperationID] || op.OperationID == "" || op.Summary == "" {
					t.Errorf("%s %s: operationId or summary is missing, or operationId is duplicated", method, path)
				}
				ids[op.OperationID] = true
				var inPath []string
				for _, param := range op.Parameters {
					if param.Description == "" {
						t.Errorf("%s %s: %s has no description", method, path, param.Name)
					}
					if param.In == "path" {
						inPath = append(inPath, "{"+param.Name+"}")
						if !param.Required {
							t.Errorf("%s %s: path parameter %s is not required", method, path, param.Name)
						}
					}
				}
				if got, want := strings.Join(inPath, ""), strings.Join(placeholder.FindAllString(path, -1), ""); got != want {
					t.Errorf("%s %s: path parameters are %s", method, path, got)
				}
			}
		}
		used := map[string]bool{}
		for _, m := range regexp.MustCompile(`"#/components/schemas/(\w+)"`).FindAllSubmatch(b, -1) {
			used[string(m[1])] = true
			if doc.Components.Schemas[string(m[1])] == nil {
				t.Errorf("no schema for %s", m[1])
			}
		}
		if len(ids) == 0 || len(used) != len(doc.Components.Schemas) {
			t.Errorf("%s: %d APIs, %d schemas used, %d schemas defined", p.dir, len(ids), len(used), len(doc.Components.Schemas))
		}
	}
}

// Checks that code that cannot be documented accurately results in an error.
func TestErrors(t *testing.T) {
	const good = `package p

// VMService manages VMs.
type VMService struct{}

// VM is a VM.
type VM struct {
	// The ID.
	ID int ` + "`json:\"vmid\"`" + `
}

// Get gets a VM. It is fast.
//
//	GET /nodes/{node}/x
//
// Permissions: none on /vms/<vmid>
//
// Upstream: repo file
func (s *VMService) Get(ctx context.Context, node string) (VM, error) {
	return api.Call[VM](ctx, s.api, "GET /nodes/{node}/x", nil, node)
}
`
	generate := func(code string) (string, error) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "p"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "p", "p.go"), []byte(code), 0o644); err != nil {
			t.Fatal(err)
		}
		files, err := product{dir: "p", path: map[string]string{"node": "Node."}}.generate(dir)
		return string(files[filepath.Join(dir, "openapi", "p.json")]), err
	}

	doc, err := generate(good)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"summary": "Gets a VM"`, `"description": "It is fast.\n\n**Go:**`, "/vms/&lt;vmid&gt;", `"Manages VMs."`} {
		if !strings.Contains(doc, want) {
			t.Errorf("document does not contain %s", want)
		}
	}

	for _, change := range [][2]string{
		{"//	GET /nodes/{node}/x", "//	GET /nodes/{node}/y"},
		{"//	GET /nodes/{node}/x", "//	POST /nodes/{node}/x"},
		{"// Permissions: none on /vms/<vmid>", "//"},
		{"// Upstream: repo file", "//"},
		{"	// The ID.\n", ""},
		{"ID int", "ID complex128"},
		{" `json:\"vmid\"`", ""},
		{"nil, node)", "nil, ctx)"},
		{"nil, node)", "params, node)"},
		{"return api.Call[VM]", "return other[VM]"},
	} {
		if !strings.Contains(good, change[0]) {
			t.Fatal(change)
		}
		if _, err := generate(strings.Replace(good, change[0], change[1], 1)); err == nil {
			t.Errorf("no error after changing %q to %q", change[0], change[1])
		}
	}
}
