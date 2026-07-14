package handlers

import (
	"fmt"
	"net/http"
)

// todo writes a lightweight placeholder response for endpoints that don't have
// a real implementation yet. It exists so the entire router compiles and
// serves traffic from day one; real implementations replace these one file
// at a time (public.go, auth.go, my.go, admin.go, analytics.go).
func (d *Deps) todo(w http.ResponseWriter, r *http.Request, name string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><meta charset=utf-8><title>%s</title>`+
		`<style>body{font-family:system-ui;padding:2rem;background:#fdf8ee;color:#2b2822}</style>`+
		`<h1>%s</h1><p>Not implemented yet.</p><p><a href="/">Home</a></p>`, name, name)
}
