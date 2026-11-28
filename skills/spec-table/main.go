// main serves repository YAML test rows from testdata/testcases as HTML through spec-table.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	parser "github.com/a-h/templ/parser/v2"
	"gopkg.in/yaml.v3"
)

//go:embed page.html
var pageSrc string

var page = template.Must(template.New("page").Funcs(template.FuncMap{"rows": rows}).Parse(pageSrc))

// rows labels a count with its singular or plural unit: 1 row, 58 rows.
func rows(n int) string {
	if n == 1 {
		return "1 row"
	}
	return fmt.Sprintf("%d rows", n)
}

func main() {
	root := flag.String("root", ".", "the repository root")
	port := flag.Int("port", 4011, "the port to serve on")
	flag.Parse()
	abs, err := filepath.Abs(*root)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("spec-table: http://127.0.0.1:%d/ from %s", *port, abs)
	var srv http.Server
	srv.Addr = fmt.Sprintf("127.0.0.1:%d", *port)
	srv.Handler = server{root: abs}
	srv.ReadHeaderTimeout = 10 * time.Second
	log.Fatal(srv.ListenAndServe())
}

// Spec holds test rows and metadata from one YAML file.
type Spec struct {
	Path    string   // Path is relative to the repository root, e.g. internal/transform/testdata/testcases/sugar.yaml.
	File    string   // File is the filename, e.g. sugar.yaml.
	Package string   // Package names the package directory, e.g. internal/transform.
	Columns []string // Columns lists row keys in their first-seen order.
	Rows    []Row
	Counts  []Count
}

// Row holds one test case from a spec.
type Row struct {
	N     int // N is the row's one-based position in the file.
	Line  int // Line is the source line where the row mapping begins.
	Title string
	Cells []Cell // Cells holds nonempty values in column order, excluding the title.
}

// Cell holds one row value and its display information.
type Cell struct {
	Column string
	Text   string
	Short  bool   // Short identifies newline-free text of at most 80 bytes for inline display.
	Diff   []Line // Diff compares formatted Text against its formatted base column, when present.
}

// Count records filled and total rows for a mark column, such as sugar2.
type Count struct {
	Column        string
	Filled, Total int
}

// Group collects specs belonging to one package directory.
type Group struct {
	Package string
	Specs   []Spec
}

// View supplies page data for grouped index entries or an individual spec.
type View struct {
	Groups []Group
	Files  int
	Rows   int
	Spec   *Spec
}

// server serves index and spec pages, loading their files afresh for each successful request.
type server struct{ root string }

func (s server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	paths, err := find(s.root)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var view View
	rel := strings.TrimPrefix(r.URL.Path, "/spec/")
	switch {
	case r.URL.Path == "/":
		for _, p := range paths {
			spec, err := load(s.root, p)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if n := len(view.Groups); n == 0 || view.Groups[n-1].Package != spec.Package {
				view.Groups = append(view.Groups, Group{Package: spec.Package, Specs: nil})
			}
			last := &view.Groups[len(view.Groups)-1]
			last.Specs = append(last.Specs, spec)
			view.Files++
			view.Rows += len(spec.Rows)
		}
	case slices.Contains(paths, rel):
		spec, err := load(s.root, rel)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		view.Spec = &spec
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, view); err != nil {
		log.Print(err)
	}
}

// find lists specs beneath root as sorted relative paths with slash separators.
func find(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() && p != root && (strings.HasPrefix(name, ".") || name == "node_modules") {
			return filepath.SkipDir
		}
		dir := filepath.Dir(p)
		if d.IsDir() || filepath.Ext(name) != ".yaml" || filepath.Base(dir) != "testcases" || filepath.Base(filepath.Dir(dir)) != "testdata" {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return fmt.Errorf("spec path %s: %w", p, err)
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	slices.Sort(paths)
	return paths, err //nolint:wrapcheck // WalkDir returns the error of the function above.
}

// load reads test rows from a spec file.
func load(root, rel string) (Spec, error) {
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // The page serves spec files of the root that the user names.
	if err != nil {
		return Spec{}, fmt.Errorf("read %s: %w", rel, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return Spec{}, fmt.Errorf("%s: %w", rel, err)
	}
	spec := Spec{Path: rel, File: path.Base(rel), Package: path.Dir(path.Dir(path.Dir(rel))), Columns: nil, Rows: nil, Counts: nil}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return spec, nil
	}
	list := doc.Content[0]
	if list.Kind != yaml.SequenceNode {
		return spec, fmt.Errorf("%s: not a list of rows", rel)
	}
	var raws []map[string]string
	var lines []int
	for _, m := range list.Content {
		if m.Kind != yaml.MappingNode {
			return spec, fmt.Errorf("%s:%d: a row is a mapping", rel, m.Line)
		}
		raw := map[string]string{}
		for i := 0; i+1 < len(m.Content); i += 2 {
			k := m.Content[i].Value
			if !slices.Contains(spec.Columns, k) {
				spec.Columns = append(spec.Columns, k)
			}
			raw[k] = cellText(m.Content[i+1])
		}
		raws = append(raws, raw)
		lines = append(lines, m.Line)
	}
	title := titleColumn(spec.Columns)
	for i, raw := range raws {
		row := Row{N: i + 1, Line: lines[i], Title: raw[title], Cells: nil}
		for _, col := range spec.Columns {
			text := raw[col]
			if col == title || text == "" {
				continue
			}
			cell := Cell{Column: col, Text: text, Short: !strings.Contains(text, "\n") && len(text) <= 80, Diff: nil}
			if base, ok := baseColumn(col); ok && raw[base] != "" {
				cell.Diff = diffLines(formatted(raw[base]), formatted(text))
			}
			row.Cells = append(row.Cells, cell)
		}
		spec.Rows = append(spec.Rows, row)
	}
	spec.Counts = marks(spec.Columns, raws)
	return spec, nil
}

// cellText returns scalar values directly and serializes other nodes, including lists and mappings.
func cellText(n *yaml.Node) string {
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	out, err := yaml.Marshal(n)
	if err != nil {
		return n.Value
	}
	return strings.TrimRight(string(out), "\n")
}

// titleColumn chooses name, then description, then the first column; no columns yields nothing.
func titleColumn(columns []string) string {
	for _, c := range []string{"name", "description"} {
		if slices.Contains(columns, c) {
			return c
		}
	}
	if len(columns) == 0 {
		return ""
	}
	return columns[0]
}

// baseColumn selects diff bases: template for want; x2 maps to nonempty x.
func baseColumn(col string) (string, bool) {
	switch {
	case col == "want":
		return "template", true
	case len(col) > 1 && strings.HasSuffix(col, "2"):
		return strings.TrimSuffix(col, "2"), true
	}
	return "", false
}

// marks counts rows in partially-filled columns sharing one newline-free value, at most sixteen bytes.
func marks(columns []string, rows []map[string]string) []Count {
	// For example, sugar2 may contain only yes and empty values.
	var counts []Count
	for _, col := range columns {
		filled, mark := 0, ""
		for _, r := range rows {
			v := r[col]
			if v == "" {
				continue
			}
			if filled++; filled == 1 {
				mark = v
			}
			if v != mark || strings.Contains(v, "\n") || len(v) > 16 {
				mark = ""
			}
		}
		if mark != "" && filled < len(rows) {
			counts = append(counts, Count{col, filled, len(rows)})
		}
	}
	return counts
}

// formatted applies templ formatting to snippets, preserving input on parse or write errors.
func formatted(text string) string {
	tf, err := parser.ParseString("package p\n\n" + text + "\n")
	if err != nil {
		return text
	}
	var b strings.Builder
	if err := tf.Write(&b); err != nil {
		return text
	}
	_, body, _ := strings.Cut(b.String(), "package p\n")
	return strings.TrimSpace(body)
}
