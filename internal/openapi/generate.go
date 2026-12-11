package main

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// product is a package to document.
type product struct {
	dir, name, version  string
	server, token, note string
	boolean             object            // schema of a Go bool
	errors              object            // body of an error response
	path                map[string]string // descriptions of the path parameters
}

// object is a JSON object that preserves the order of its members.
type object []member

type member struct {
	key   string
	value any
}

func (o object) MarshalJSONTo(e *jsontext.Encoder) error {
	if err := e.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	for _, m := range o {
		if err := e.WriteToken(jsontext.String(m.key)); err != nil {
			return err
		}
		if err := json.MarshalEncode(e, m.value); err != nil {
			return err
		}
	}
	return e.WriteToken(jsontext.EndObject)
}

// sorted returns m as a JSON object sorted by key.
func sorted(m map[string]object) (o object) {
	for _, k := range slices.Sorted(maps.Keys(m)) {
		o = append(o, member{k, m[k]})
	}
	return o
}

// generator documents a single package.
type generator struct {
	product
	structs map[string]structType
	schemas map[string]object // schemas of the structs used in the document
}

type structType struct {
	doc string
	ast *ast.StructType
}

// generate reads the package under root and returns the names and contents of the files to write.
func (p product) generate(root string) (map[string][]byte, error) {
	names, err := filepath.Glob(filepath.Join(root, p.dir, "*.go"))
	if err != nil {
		return nil, err
	}
	g := &generator{product: p, structs: map[string]structType{}, schemas: map[string]object{}}
	var methods []*ast.FuncDecl
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if t, ok := s.(*ast.TypeSpec); ok {
						if st, ok := t.Type.(*ast.StructType); ok {
							g.structs[t.Name.Name] = structType{cmp.Or(t.Doc, d.Doc).Text(), st}
						}
					}
				}
			case *ast.FuncDecl:
				if strings.HasSuffix(service(d), "Service") && d.Name.IsExported() {
					methods = append(methods, d)
				}
			}
		}
	}

	paths := map[string]map[string]object{}
	tags := map[string]object{}
	for _, m := range methods {
		tag := strings.TrimSuffix(service(m), "Service")
		method, path, op, err := g.operation(tag, m)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", tag, m.Name.Name, err)
		}
		if paths[path] == nil {
			paths[path] = map[string]object{}
		}
		if paths[path][method] != nil {
			return nil, fmt.Errorf("%s.%s: another function already calls %s %s", tag, m.Name.Name, method, path)
		}
		paths[path][method] = op
		tags[tag] = object{{"name", tag}, {"description", summary(service(m), g.structs[service(m)].doc)}}
	}
	sortedPaths := map[string]object{}
	for path, ops := range paths {
		sortedPaths[path] = sorted(ops)
	}
	var sortedTags []object
	for _, t := range slices.Sorted(maps.Keys(tags)) {
		sortedTags = append(sortedTags, tags[t])
	}

	title := p.name + " API"
	info := "The APIs covered by the go-proxmox SDK, with the Go method to call for each. " +
		"Based on " + p.name + " " + p.version + "."
	if p.note != "" {
		info += "\n\n" + p.note
	}
	doc := object{
		{"openapi", "3.0.3"},
		{"info", object{{"title", title}, {"version", p.version}, {"description", info}}},
		{"servers", []object{{
			{"url", p.server},
			{"variables", object{{"host", object{{"default", "localhost"}, {"description", "Host name or IP address of the server."}}}}},
		}}},
		{"security", []object{{{"token", []string{}}}}},
		{"tags", sortedTags},
		{"paths", sorted(sortedPaths)},
		{"components", object{
			{"schemas", sorted(g.schemas)},
			{"securitySchemes", object{{"token", object{
				{"type", "apiKey"}, {"in", "header"}, {"name", "Authorization"},
				{"description", "API token in the form `" + p.token + "`."},
			}}}},
		}},
	}
	b, err := json.Marshal(doc, jsontext.WithIndent("  "))
	if err != nil {
		return nil, err
	}
	// Embed the document in the <script> of the HTML.
	inline, err := json.Marshal(doc, jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	if err != nil {
		return nil, err
	}
	html := strings.NewReplacer("TITLE", title, "SPEC", string(inline)).Replace(page)
	return map[string][]byte{
		filepath.Join(root, "openapi", p.dir+".json"): append(b, '\n'),
		filepath.Join(root, "openapi", p.dir+".html"): []byte(html),
	}, nil
}

// page is the HTML that displays the document. It does not allow calling the API from the document.
const page = `<!DOCTYPE html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>TITLE</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.36.0/swagger-ui.css"
  integrity="sha384-z/AtSaOHGn5MJ5auAHXUypohywlIWLBZo1jeGmhdpVIbCnFhxAH92cwdV41oyINc" crossorigin="anonymous">
<body>
<div id="ui"></div>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.36.0/swagger-ui-bundle.js"
  integrity="sha384-fUpRgC19yPykTqzdrUbdAg8NTiu16NEKf9U12J+IJWCg8/1mEI8f2+PEIz60Wyd+" crossorigin="anonymous"></script>
<script>
SwaggerUIBundle({dom_id: "#ui", supportedSubmitMethods: [], spec: SPEC})
</script>
</body>
</html>
`

// service returns the name of the type that the method belongs to.
func service(d *ast.FuncDecl) string {
	if d.Recv == nil {
		return ""
	}
	if s, ok := d.Recv.List[0].Type.(*ast.StarExpr); ok {
		return s.X.(*ast.Ident).Name
	}
	return ""
}

// operation converts a method that calls api.Call to an operation of the document.
func (g *generator) operation(tag string, m *ast.FuncDecl) (method, path string, op object, err error) {
	// return api.Call[Result](ctx, s.api, "METHOD /path", params, path values...)
	var call *ast.CallExpr
	var result ast.Expr
	ast.Inspect(m, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if i, ok := c.Fun.(*ast.IndexExpr); ok {
				if f, ok := i.X.(*ast.SelectorExpr); ok && f.Sel.Name == "Call" {
					call, result = c, i.Index
				}
			}
		}
		return true
	})
	if call == nil || len(call.Args) < 4 {
		return "", "", nil, fmt.Errorf("does not call api.Call")
	}
	lit, ok := call.Args[2].(*ast.BasicLit)
	if !ok {
		return "", "", nil, fmt.Errorf("route is not a string literal")
	}
	route, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", "", nil, err
	}
	method, path, _ = strings.Cut(route, " ")

	doc, err := parseDoc(m, route)
	if err != nil {
		return "", "", nil, err
	}

	args := map[string]ast.Expr{}
	var signature []string
	for _, f := range m.Type.Params.List {
		for _, n := range f.Names {
			args[n.Name] = f.Type
			signature = append(signature, n.Name)
		}
	}
	var params []object
	var placeholders, values []string
	for s := range strings.SplitSeq(path, "/") {
		if name, ok := strings.CutPrefix(s, "{"); ok {
			placeholders = append(placeholders, strings.TrimSuffix(name, "}"))
		}
	}
	for _, a := range call.Args[4:] {
		id, ok := a.(*ast.Ident)
		if !ok {
			return "", "", nil, fmt.Errorf("path value is not an argument of the method")
		}
		values = append(values, id.Name)
	}
	if !slices.Equal(placeholders, values) {
		return "", "", nil, fmt.Errorf("path parameters %v and passed values %v have different names", placeholders, values)
	}
	for _, name := range placeholders {
		if g.path[name] == "" {
			return "", "", nil, fmt.Errorf("main.go has no description for {%s}", name)
		}
		schema, err := g.schema(args[name])
		if err != nil {
			return "", "", nil, err
		}
		params = append(params, object{{"name", name}, {"in", "path"}, {"required", true},
			{"description", g.path[name]}, {"schema", schema}})
	}

	var body object
	if id, ok := call.Args[3].(*ast.Ident); !ok || id.Name != "nil" {
		t, ok := args["params"].(*ast.Ident)
		if !ok {
			return "", "", nil, fmt.Errorf("params is not a struct")
		}
		if method == "GET" || method == "DELETE" {
			fields, err := g.fields(t.Name)
			if err != nil {
				return "", "", nil, err
			}
			for _, f := range fields {
				params = append(params, object{{"name", f.name}, {"in", "query"}, {"required", f.required},
					{"description", f.doc}, {"schema", f.schema}})
			}
		} else {
			schema, err := g.schema(t)
			if err != nil {
				return "", "", nil, err
			}
			fields, err := g.fields(t.Name)
			if err != nil {
				return "", "", nil, err
			}
			required := slices.ContainsFunc(fields, func(f field) bool { return f.required })
			body = object{{"required", required}, {"content", content(schema)}}
		}
	}

	data, err := g.schema(result)
	if err != nil {
		return "", "", nil, err
	}
	if r := m.Type.Results.List[0]; len(r.Names) > 0 && r.Names[0].Name == "upid" {
		data = append(data, member{"description", "UPID (unique task ID) of the started task."})
	}

	op = object{
		{"tags", []string{tag}},
		{"operationId", tag + "." + m.Name.Name},
		{"summary", doc.summary},
		{"description", doc.description(fmt.Sprintf("client.%s.%s(%s)", tag, m.Name.Name, strings.Join(signature, ", ")))},
	}
	if params != nil {
		op = append(op, member{"parameters", params})
	}
	if body != nil {
		op = append(op, member{"requestBody", body})
	}
	return strings.ToLower(method), path, append(op, member{"responses", object{
		{"200", object{{"description", "OK"}, {"content", content(object{
			{"type", "object"}, {"properties", object{{"data", data}}},
		})}}},
		{"default", object{{"description", "The request was rejected or failed."}, {"content", g.errors}}},
	}}), nil
}

func content(schema object) object {
	return object{{"application/json", object{{"schema", schema}}}}
}

// doc is the doc comment of a method.
type doc struct{ summary, details, permissions, upstream string }

// parseDoc splits the doc comment of a method. It returns an error if the documented route differs from the one that is called.
func parseDoc(m *ast.FuncDecl, route string) (d doc, err error) {
	var documented string
	for i, p := range strings.Split(m.Doc.Text(), "\n\n") {
		code := strings.HasPrefix(p, "\t")
		p = join(p)
		if s, ok := strings.CutPrefix(p, "Permissions: "); ok {
			d.permissions = s
		} else if s, ok := strings.CutPrefix(p, "Upstream: "); ok {
			d.upstream = s
		} else if code {
			documented = p
		} else if i == 0 {
			first, rest, _ := strings.Cut(summary(m.Name.Name, p), ". ")
			d.summary, d.details = strings.TrimSuffix(first, "."), rest
		} else {
			d.details = strings.TrimSpace(d.details + "\n\n" + p)
		}
	}
	switch {
	case d.summary == "":
		return d, fmt.Errorf("no doc comment")
	case documented != route:
		return d, fmt.Errorf("doc comment says %q, but the method calls %q", documented, route)
	case d.permissions == "" || d.upstream == "":
		return d, fmt.Errorf("doc comment has no Permissions or Upstream")
	}
	return d, nil
}

func (d doc) description(call string) string {
	s := ""
	if d.details != "" {
		s = d.details + "\n\n"
	}
	// Keep the viewer from removing text such as <vmid> as an HTML tag.
	escape := strings.NewReplacer("<", "&lt;", ">", "&gt;")
	return escape.Replace(s) + "**Go:** `" + call + "`\n\n**Permissions:** " + escape.Replace(d.permissions) + "\n\n**Upstream:** " + d.upstream
}

// prose removes Upstream from a doc comment and joins the lines of each paragraph.
func prose(s string) string {
	var out []string
	for p := range strings.SplitSeq(s, "\n\n") {
		if p = join(p); !strings.HasPrefix(p, "Upstream: ") {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n\n")
}

func join(s string) string { return strings.Join(strings.Fields(s), " ") }

// summary removes the leading name from the doc comment of name.
func summary(name, doc string) string {
	s := strings.TrimPrefix(prose(doc), name+" ")
	return strings.ToUpper(s[:min(1, len(s))]) + s[min(1, len(s)):]
}

// schema converts a Go type to a schema.
func (g *generator) schema(t ast.Expr) (object, error) {
	switch t := t.(type) {
	case *ast.Ident:
		switch t.Name {
		case "string":
			return object{{"type", "string"}}, nil
		case "bool":
			return slices.Clone(g.boolean), nil
		case "int":
			return object{{"type", "integer"}}, nil
		case "int64":
			return object{{"type", "integer"}, {"format", "int64"}}, nil
		case "float64":
			return object{{"type", "number"}}, nil
		}
		if _, ok := g.structs[t.Name]; ok {
			return g.ref(t.Name)
		}
	case *ast.StarExpr:
		return g.schema(t.X)
	case *ast.ArrayType:
		items, err := g.schema(t.Elt)
		return object{{"type", "array"}, {"items", items}}, err
	case *ast.MapType:
		values, err := g.schema(t.Value)
		return object{{"type", "object"}, {"additionalProperties", values}}, err
	case *ast.SelectorExpr: // jsontext.Value: a value with no fixed format
		if t.Sel.Name == "Value" {
			return object{}, nil
		}
	}
	return nil, fmt.Errorf("type cannot be documented: %s", types.ExprString(t))
}

// ref adds the schema of a struct to the document and returns a schema that refers to it.
func (g *generator) ref(name string) (object, error) {
	if _, ok := g.schemas[name]; !ok {
		g.schemas[name] = nil // set first, because a struct may refer to itself
		fields, err := g.fields(name)
		if err != nil {
			return nil, err
		}
		schema := object{{"type", "object"}, {"description", prose(g.structs[name].doc)}}
		var properties object
		var required []string
		var rest any
		for _, f := range fields {
			if f.name == "" {
				f.schema = append(object{{"description", f.doc}}, f.schema...)
				rest = f.schema
				continue
			}
			if f.required {
				required = append(required, f.name)
			}
			s := f.schema
			if len(s) == 1 && s[0].key == "$ref" { // a $ref cannot have a description next to it
				s = object{{"allOf", []object{s}}}
			}
			properties = append(properties, member{f.name, append(slices.Clone(s), member{"description", f.doc})})
		}
		if required != nil {
			schema = append(schema, member{"required", required})
		}
		schema = append(schema, member{"properties", properties})
		if rest != nil {
			schema = append(schema, member{"additionalProperties", rest})
		}
		g.schemas[name] = schema
	}
	return object{{"$ref", "#/components/schemas/" + name}}, nil
}

// field is a field of a struct. A field without a name is a map that holds all remaining values.
type field struct {
	name, doc string
	required  bool // whether it must be sent in a request
	schema    object
}

// fields returns the fields of a struct, including those of embedded structs.
func (g *generator) fields(name string) (out []field, err error) {
	for _, f := range g.structs[name].ast.Fields.List {
		if len(f.Names) == 0 {
			embedded, err := g.fields(f.Type.(*ast.Ident).Name)
			if err != nil {
				return nil, err
			}
			out = append(out, embedded...)
			continue
		}
		if f.Tag == nil {
			return nil, fmt.Errorf("%s.%s has no json tag", name, f.Names[0])
		}
		raw, _ := strconv.Unquote(f.Tag.Value)
		tag, options, _ := strings.Cut(reflect.StructTag(raw).Get("json"), ",")
		d := prose(f.Doc.Text())
		if d == "" {
			return nil, fmt.Errorf("%s.%s has no doc comment", name, f.Names[0])
		}
		t := f.Type
		if tag == "" { // json:",embed"
			t = t.(*ast.MapType).Value
		}
		schema, err := g.schema(t)
		if err != nil {
			return nil, err
		}
		// Any value may be missing from a response, so only parameters are marked as required.
		request := strings.Contains(g.structs[name].doc, " holds the parameters of ")
		out = append(out, field{tag, d, request && options == "", schema})
	}
	return out, nil
}
