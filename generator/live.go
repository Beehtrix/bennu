// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package generator

import (
	"bytes"
	"fmt"
	"go/format"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	parser "github.com/a-h/templ/parser/v2"
	"github.com/bilus/live-templ/gosrc"
	"github.com/bilus/live-templ/tree"
)

// liveGenerator writes the _live.go file of a template file.
type liveGenerator struct {
	templPath string // the template, as livegen was given it
	livePath  string // the file this generator writes
	pkg       gosrc.Package
	inliner   dispatchInliner // lists what a page's table gets for its nested instances
	buf       bytes.Buffer
}

// newLiveGenerator is the generator for a template file and the _live.go
// file beside it.
func newLiveGenerator(templPath, livePath string) *liveGenerator {
	return &liveGenerator{templPath: templPath, livePath: livePath}
}

// generate writes formatted text to the file.
func (g *liveGenerator) generate(format string, args ...any) {
	fmt.Fprintf(&g.buf, format, args...)
}

// run generates the file for a parsed template file that has live
// templates.
func (g *liveGenerator) run(tf *parser.TemplateFile) ([]byte, error) {
	var err error
	if g.pkg, err = gosrc.Parse(filepath.Dir(g.templPath)); err != nil {
		return nil, err
	}
	g.inliner = newDispatchInliner(g.pkg)
	for _, n := range tf.Nodes {
		t, ok := n.(*parser.HTMLTemplate)
		if !ok {
			continue
		}
		if err := g.generateTemplateCode(t); err != nil {
			return nil, err
		}
	}
	if g.buf.Len() == 0 {
		return nil, nil
	}
	body := g.buf.String()
	paths, err := keptImports(tf, body)
	if err != nil {
		return nil, err
	}
	g.buf.Reset()
	g.generateHeader(tf.Package.Expression.Value, paths)
	g.buf.WriteString(body)
	src, err := format.Source(g.buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format: %w", err)
	}
	return placeDirectives(src, g.livePath), nil
}

// keptImports is the template file's imports that are in use by the
// generated code.
func keptImports(tf *parser.TemplateFile, body string) ([]string, error) {
	treePkgPath := reflect.TypeOf((*tree.Tree)(nil)).Elem().PkgPath()
	paths := []string{treePkgPath}
	for _, n := range tf.Nodes {
		g, ok := n.(*parser.TemplateFileGoExpression)
		if !ok {
			continue
		}
		src := "package p\n" + g.Expression.Value
		imports, err := gosrc.ParseImports(src)
		if err != nil {
			return nil, err
		}

		for _, imp := range imports {
			if imp.Path == treePkgPath {
				continue
			}
			named := regexp.MustCompile(`\b` + regexp.QuoteMeta(imp.Name()) + `\.`)
			if named.MatchString(body) {
				paths = append(paths, imp.Path)
			}
		}
	}
	if strings.Contains(body, "form.Decode(") && !slices.Contains(paths, formPath) {
		paths = append(paths, formPath)
	}
	return paths, nil
}

// generateTemplateCode writes a template's tree rendering function, its
// dispatch table and its DispatchTarget method.
func (g *liveGenerator) generateTemplateCode(t *parser.HTMLTemplate) error {
	templ, err := parseLiveTemplate(t)
	if err != nil {
		return err
	}
	if err := g.generateTreeFunc(templ); err != nil {
		return fmt.Errorf("template %s: %w", templ.name, err)
	}
	if err := g.generateDispatchTable(templ); err != nil {
		return fmt.Errorf("template %s: %w", templ.name, err)
	}
	if err := g.generateDispatchTarget(templ); err != nil {
		return fmt.Errorf("template %s: %w", templ.name, err)
	}
	return nil
}

// quoteAll writes statics as a Go string literal list.
func quoteAll(statics []string) string {
	quoted := make([]string, len(statics))
	for i, s := range statics {
		quoted[i] = strconv.Quote(s)
	}
	return strings.Join(quoted, ", ")
}

// paramList writes parameters the way a signature lists them.
func paramList(params []gosrc.Param) string {
	list := make([]string, len(params))
	for i, p := range params {
		list[i] = p.String()
	}
	return strings.Join(list, ", ")
}

// renderTreeFuncName is the tree rendering function's name for a template:
// helloPage becomes helloPageTree.
func renderTreeFuncName(templateName string) string {
	return fmt.Sprintf("%sTree", templateName)
}

// marked is the excerpt between a directive to the template and one back.
func (g *liveGenerator) marked(e excerpt) string {
	if strings.Contains(e.text, atMarkerPrefix) || strings.Contains(e.text, backMarker) {
		panic("livegen: a marked excerpt inside another: " + e.text)
	}
	return atMarker(g.templPath, e.at) + e.text + backMarker
}

// atMarker stands in for a directive to a template position, and
// backMarker for one back to the generated file, until placeDirectives
// writes them.
const (
	atMarkerPrefix = "/*@at "
	backMarker     = "/*@back@*/"
)

func atMarker(path string, at position) string {
	return fmt.Sprintf("%s%s:%d:%d@*/", atMarkerPrefix, path, at.line, at.col)
}

// placeDirectives writes the line directives over their markers in the
// formatted file, the returning ones at their own positions.
func placeDirectives(src []byte, livePath string) []byte {
	text := string(src)
	for {
		i := strings.Index(text, atMarkerPrefix)
		if i < 0 {
			break
		}
		end := strings.Index(text[i:], "@*/") + i
		spec := text[i+len(atMarkerPrefix) : end]
		head := strings.TrimSuffix(text[:i], " ")
		rest := strings.TrimPrefix(text[end+len("@*/"):], " ")
		text = fmt.Sprintf("%s/*line %s*/%s", head, spec, rest)
	}
	for {
		i := strings.Index(text, backMarker)
		if i < 0 {
			break
		}
		head := strings.TrimSuffix(text[:i], " ")
		tail := strings.TrimPrefix(text[i+len(backMarker):], " ")
		line := 1 + strings.Count(head, "\n")
		start := len(head) - strings.LastIndex(head, "\n")
		directive := fmt.Sprintf("/*line %s:%d:%d*/", livePath, line, start)
		for width := 0; width != len(directive); {
			width = len(directive)
			directive = fmt.Sprintf("/*line %s:%d:%d*/", livePath, line, start+width)
		}
		text = head + directive + tail
	}
	return []byte(text)
}

// targetName is the segment naming a call's instance: its id, or its
// state's type.
func (g *liveGenerator) targetName(c componentSlot) (string, error) {
	if !c.id.IsEmpty() {
		return c.id.String(), nil
	}
	callee, ok := g.inliner.templates[c.callee]
	if !ok {
		return "", fmt.Errorf("@%s: livegen cannot read %s, so name the instance with lv.WithID", c.callee, c.callee)
	}
	state, err := callee.stateParam()
	if err != nil {
		return "", fmt.Errorf("@%s: %w", c.callee, err)
	}
	return state.Type.Name, nil
}
