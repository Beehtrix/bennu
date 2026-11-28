package generr_test

import (
	"errors"
	"go/token"
	"testing"

	"github.com/a-h/parse"
	parser "github.com/a-h/templ/parser/v2"

	"github.com/bilus/bennu/internal/generator2/internal/generr"
)

func TestWrapTemplateError(t *testing.T) {
	cause := errors.New("cause")
	at := parser.Position{Line: 4, Col: 2, Index: 0}
	cases := []struct {
		name string
		err  error
		want string
	}{
		{name: "an error with a position", err: generr.NewSyntaxError(at, "the call %s is not supported", "x.y()"), want: "page.templ:5:3: the call x.y() is not supported"},
		{name: "an error without a position", err: cause, want: "page.templ: cause"},
		{name: "an error of templ's parser", err: parse.Error("<div>: close tag not found", parse.Position{Line: 4, Col: 0, Index: 0}), want: "page.templ:5:1: <div>: close tag not found"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := generr.WrapTemplateError("page.templ", c.err).Error(); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestWrapTemplateError_ErrorOfTemplsParser(t *testing.T) {
	cases := []struct {
		name  string
		templ string
		want  string
	}{
		{
			name:  "an element without its close tag",
			templ: "package page\n\ntempl page() {\n\t<p>Hi</p>\n<div>\n}\n",
			want:  "page.templ:6:1: <div>: close tag not found",
		},
		{
			name:  "an expression without its close brace",
			templ: "package page\n\ntempl page(name string) {\n\t<p>{ name</p>\n}\n",
			want:  "page.templ:4:7: string expression: missing close brace",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := parser.ParseString(c.templ)
			if err == nil {
				t.Fatal("templ's parser accepts the file")
			}
			if got := generr.WrapTemplateError("page.templ", err).Error(); got != c.want {
				t.Errorf("got %q, want %q; templ's own text is %q", got, c.want, err)
			}
		})
	}
}

func TestRelative(t *testing.T) {
	const root = "/work/app"
	at := parser.Position{Line: 4, Col: 2, Index: 0}
	templErr := generr.WrapTemplateError("/work/app/ui/card.templ", generr.NewSyntaxError(at, "the call x.y() is not supported"))
	goErr := generr.NewGoError(token.Position{Filename: "/work/app/page.templ", Offset: 0, Line: 6, Column: 10}, "c.Missing undefined")
	other := errors.New("write /work/app/page_templ.go: permission denied")
	cases := []struct {
		name string
		err  error
		want string
	}{
		{name: "a templ file under the root", err: generr.WrapTemplateError("/work/app/page.templ", generr.NewSyntaxError(at, "x")), want: "page.templ:5:3: x"},
		{name: "a templ file in a directory below the root", err: templErr, want: "ui/card.templ:5:3: the call x.y() is not supported"},
		{name: "a templ file outside the root", err: generr.WrapTemplateError("/work/lib/page.templ", generr.NewSyntaxError(at, "x")), want: "/work/lib/page.templ:5:3: x"},
		{name: "a position of the compiler", err: goErr, want: "page.templ:6:10: c.Missing undefined"},
		{name: "two errors joined", err: errors.Join(goErr, templErr), want: "page.templ:6:10: c.Missing undefined\nui/card.templ:5:3: the call x.y() is not supported"},
		{name: "an error that names no templ file", err: other, want: "write /work/app/page_templ.go: permission denied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := generr.RelativePaths(root, c.err).Error(); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
	if err := generr.RelativePaths(root, nil); err != nil {
		t.Errorf("got %v for no error, want nil", err)
	}
}
