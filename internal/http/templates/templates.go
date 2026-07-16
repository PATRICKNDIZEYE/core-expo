// Package templates loads and renders every .html template used by the app.
// Templates are embedded into the binary via go:embed so the shipped binary
// is self-contained.
package templates

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"strings"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/http/view"
	"github.com/patrickndizeye/expo-hub/internal/i18n"
)

//go:embed layouts/*.html pages/*.html partials/*.html
var files embed.FS

// Registry holds parsed template sets keyed by page name. Each entry is a
// fully composed template that includes the base layout + the page + all
// partials the page references.
type Registry struct {
	sets map[string]*template.Template
}

// funcMap contains helpers usable inside every template.
func funcMap() template.FuncMap {
	return template.FuncMap{
		"t":     i18n.T,
		"upper": strings.ToUpper,
		"lower": strings.ToLower,
		"add":   func(a, b int) int { return a + b },
		"sub":   func(a, b int) int { return a - b },
		"seq": func(n int) []int {
			s := make([]int, n)
			for i := 0; i < n; i++ {
				s[i] = i
			}
			return s
		},
		"dict": func(kvs ...any) (map[string]any, error) {
			if len(kvs)%2 != 0 {
				return nil, fmt.Errorf("dict expects even args")
			}
			m := make(map[string]any, len(kvs)/2)
			for i := 0; i < len(kvs); i += 2 {
				k, ok := kvs[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict key must be string")
				}
				m[k] = kvs[i+1]
			}
			return m, nil
		},
		// cents renders a *int64 price in whole units for form inputs.
		"cents": func(c *int64) string {
			if c == nil {
				return ""
			}
			return fmt.Sprintf("%d", *c/100)
		},
		"money": func(cents *int64, currency string) string {
			if cents == nil {
				return "Ask at stand"
			}
			whole := *cents / 100
			return fmt.Sprintf("%s %s", currency, humanInt(whole))
		},
		// rwf renders a whole-RWF amount with thousands separators.
		"rwf": humanInt,
		"metersHuman": func(m float64) string {
			if m >= 1000 {
				return fmt.Sprintf("%.1f km", m/1000)
			}
			return fmt.Sprintf("%d m", int(m))
		},
		"tday": i18n.FormatDay,
		// date_range takes the *time.Time pair straight off domain.Expo.
		"date_range": func(lang string, a, b *time.Time) string {
			if a == nil || b == nil {
				return ""
			}
			return i18n.FormatRange(lang, *a, *b)
		},
		"tclock":   i18n.FormatClock,
		"dtlocal":  i18n.FormatDTLocal,
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
		// safeJS embeds server-built JSON (json.Marshal HTML-escapes <>&) as a
		// JS value; plain strings would be re-escaped into quoted JS strings.
		"safeJS": func(s string) template.JS { return template.JS(s) },
		"deref": func(p *int) int {
			if p == nil {
				return 0
			}
			return *p
		},
		"deref_str": func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		},
		// int64 promotes any numeric to int64 so cross-type comparisons in
		// the pagination widget work regardless of whether the caller passed
		// int, int64, or a bigint from the DB.
		"hasPrefix": strings.HasPrefix,
		"list":      func(vs ...any) []any { return vs },
		"int64": func(v any) int64 {
			switch x := v.(type) {
			case int:
				return int64(x)
			case int32:
				return int64(x)
			case int64:
				return x
			case uint:
				return int64(x)
			case uint32:
				return int64(x)
			case uint64:
				return int64(x)
			}
			return 0
		},
	}
}

func humanInt(n int64) string {
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	out := make([]byte, 0, len(s)+len(s)/3)
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return sign + string(out)
}

// Load walks the embedded pages directory and pre-parses every page against
// the base layout + all partials. Returns an error if any template fails to
// parse, so misuse is caught at server startup rather than on a specific
// request.
func Load() (*Registry, error) {
	base, err := template.New("base").Funcs(funcMap()).ParseFS(
		files,
		"layouts/*.html",
		"partials/*.html",
	)
	if err != nil {
		return nil, fmt.Errorf("parse base: %w", err)
	}

	entries, err := files.ReadDir("pages")
	if err != nil {
		return nil, err
	}
	sets := make(map[string]*template.Template, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".html") {
			continue
		}
		clone, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if _, err := clone.ParseFS(files, "pages/"+e.Name()); err != nil {
			return nil, fmt.Errorf("parse page %s: %w", e.Name(), err)
		}
		name := strings.TrimSuffix(e.Name(), ".html")
		sets[name] = clone
	}
	return &Registry{sets: sets}, nil
}

// Render writes the named page executed with the provided data. Layout choice
// order:
//  1. Page defines "partial" → execute that (HTMX fragments).
//  2. Data has Layout field == "app" and page defines "content" → execute "app".
//  3. Page defines "content" → execute "base".
//  4. Fall back to executing the page's own top-level template.
func (r *Registry) Render(w io.Writer, page string, data any) error {
	t, ok := r.sets[page]
	if !ok {
		return fmt.Errorf("no such template: %q", page)
	}
	if t.Lookup("partial") != nil {
		return t.ExecuteTemplate(w, "partial", data)
	}
	layout := "base"
	if d, ok := data.(*view.Data); ok && d.Layout != "" {
		layout = d.Layout
	}
	if t.Lookup("content") != nil {
		return t.ExecuteTemplate(w, layout, data)
	}
	return t.Execute(w, data)
}
