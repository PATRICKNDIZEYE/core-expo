package handlers

import (
	"net/http"
	"net/url"
	"strconv"
)

// PageMeta is the data the "pagination" template consumes. Every list page
// builds one of these instead of computing pagination in the template.
type PageMeta struct {
	Page     int
	PageSize int
	Total    int64
	From     int
	To       int
	HasPrev  bool
	HasNext  bool
	Pages    []int // clamped list of page numbers to render (e.g. 1..5)
	PrevURL  string
	NextURL  string
	BaseURL  string // href stub used by the widget; page number appended as &p=N
}

// BuildPageMeta computes pagination given the request, current page, size and
// total. It preserves incoming query-string filters via keepKeys.
func BuildPageMeta(r *http.Request, page, size int, total int64, keepKeys ...string) PageMeta {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 24
	}
	lastPage := int((total + int64(size) - 1) / int64(size))
	if lastPage < 1 {
		lastPage = 1
	}
	if page > lastPage {
		page = lastPage
	}
	from := (page-1)*size + 1
	to := from + size - 1
	if int64(to) > total {
		to = int(total)
	}
	if total == 0 {
		from, to = 0, 0
	}

	// Build a base URL fragment carrying the current filters minus the page.
	q := url.Values{}
	for _, k := range keepKeys {
		if v := r.URL.Query().Get(k); v != "" {
			q.Set(k, v)
		}
	}
	base := r.URL.Path
	if enc := q.Encode(); enc != "" {
		base += "?" + enc + "&p="
	} else {
		base += "?p="
	}

	// Window of up to 7 page numbers centred on `page`.
	const window = 7
	start := page - window/2
	if start < 1 {
		start = 1
	}
	end := start + window - 1
	if end > lastPage {
		end = lastPage
		start = end - window + 1
		if start < 1 {
			start = 1
		}
	}
	pages := make([]int, 0, end-start+1)
	for i := start; i <= end; i++ {
		pages = append(pages, i)
	}

	pm := PageMeta{
		Page:     page,
		PageSize: size,
		Total:    total,
		From:     from,
		To:       to,
		HasPrev:  page > 1,
		HasNext:  page < lastPage,
		Pages:    pages,
		BaseURL:  base,
	}
	if pm.HasPrev {
		pm.PrevURL = base + strconv.Itoa(page-1)
	}
	if pm.HasNext {
		pm.NextURL = base + strconv.Itoa(page+1)
	}
	return pm
}
