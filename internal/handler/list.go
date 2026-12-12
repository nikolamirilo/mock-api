package handler

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/nikolamirilo/mock-api/internal/render"
)

const (
	defaultLimit = 10
	maxLimit     = 100
)

// Query parameters that control paging.
var pagingParams = []string{"page", "limit", "cursor"}

// Query parameters used by other features (failure simulation), which are not filters.
var otherParams = []string{"delay", "status", "fail_rate", "retry_after"}

// multiValued is implemented by records with fields that hold several values
// (such as post tags), so that a filter matches when any of the values match.
type multiValued interface {
	FieldValues(field string) ([]string, bool)
}

type listQuery struct {
	page     int // 1-based; 0 when the request does not use page pagination
	limit    int // 0 when the request asks for every item
	cursor   string
	byCursor bool
	filters  map[string][]string
}

type badRequest string

func (e badRequest) Error() string { return string(e) }

func parseListQuery(q url.Values, fields []string) (listQuery, error) {
	lq := listQuery{filters: map[string][]string{}}

	_, hasPage := q["page"]
	_, hasLimit := q["limit"]
	_, hasCursor := q["cursor"]

	if hasPage && hasCursor {
		return lq, badRequest("use either page or cursor, not both")
	}
	if hasPage || hasLimit || hasCursor {
		lq.limit = defaultLimit
	}
	if hasLimit {
		n, err := strconv.Atoi(q.Get("limit"))
		if err != nil || n < 1 || n > maxLimit {
			return lq, badRequest(fmt.Sprintf("limit must be an integer between 1 and %d", maxLimit))
		}
		lq.limit = n
	}
	if hasCursor {
		lq.byCursor = true
		lq.cursor = q.Get("cursor")
	} else if hasPage || hasLimit {
		lq.page = 1
		if hasPage {
			n, err := strconv.Atoi(q.Get("page"))
			if err != nil || n < 1 {
				return lq, badRequest("page must be a positive integer")
			}
			lq.page = n
		}
	}

	for key, values := range q {
		if slices.Contains(pagingParams, key) || slices.Contains(otherParams, key) {
			continue
		}
		if !slices.Contains(fields, key) {
			return lq, badRequest(fmt.Sprintf("unknown filter %q, use one of: %s", key, strings.Join(fields, ", ")))
		}
		lq.filters[key] = values
	}
	return lq, nil
}

// filter keeps the records whose fields match every filter. Several values for
// the same field match when any one of them matches.
func filter[T render.Record](items []T, filters map[string][]string) []T {
	if len(filters) == 0 {
		return items
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		if matches(item, filters) {
			out = append(out, item)
		}
	}
	return out
}

func matches(item render.Record, filters map[string][]string) bool {
	header, row := item.CSVHeader(), item.CSVRow()
	for field, wanted := range filters {
		have := []string{row[slices.Index(header, field)]}
		if mv, ok := item.(multiValued); ok {
			if values, ok := mv.FieldValues(field); ok {
				have = values
			}
		}
		if !slices.ContainsFunc(wanted, func(w string) bool { return slices.Contains(have, w) }) {
			return false
		}
	}
	return true
}

func encodeCursor(id int) string {
	return base64.RawURLEncoding.EncodeToString([]byte("id:" + strconv.Itoa(id)))
}

func decodeCursor(cursor string) (int, error) {
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err == nil {
		if s, ok := strings.CutPrefix(string(b), "id:"); ok {
			if id, err := strconv.Atoi(s); err == nil {
				return id, nil
			}
		}
	}
	return 0, errors.New("invalid cursor")
}

// pageLinks holds the query values of the related pages; nil means the link is left out.
type pageLinks struct {
	first, prev, next, last url.Values
}

// paginate cuts items down to the requested page and returns the related page links.
func paginate[T any](items []T, lq listQuery, id func(T) int, q url.Values) ([]T, pageLinks, string, error) {
	var links pageLinks
	if lq.limit == 0 {
		return items, links, "", nil
	}
	with := func(set map[string]string) url.Values {
		v := url.Values{}
		for k, vs := range q {
			v[k] = slices.Clone(vs)
		}
		for _, p := range pagingParams {
			v.Del(p)
		}
		for k, val := range set {
			v.Set(k, val)
		}
		return v
	}
	limit := strconv.Itoa(lq.limit)

	if lq.byCursor {
		start := 0
		if lq.cursor != "" {
			after, err := decodeCursor(lq.cursor)
			if err != nil {
				return nil, links, "", badRequest("cursor is invalid, use the value from the X-Next-Cursor header")
			}
			i := slices.IndexFunc(items, func(item T) bool { return id(item) == after })
			if i == -1 {
				return nil, links, "", badRequest("cursor is invalid, use the value from the X-Next-Cursor header")
			}
			start = i + 1
		}
		end := min(start+lq.limit, len(items))
		page := items[start:end]
		links.first = with(map[string]string{"cursor": "", "limit": limit})
		var next string
		if end < len(items) && len(page) > 0 {
			next = encodeCursor(id(page[len(page)-1]))
			links.next = with(map[string]string{"cursor": next, "limit": limit})
		}
		return page, links, next, nil
	}

	lastPage := max(1, (len(items)+lq.limit-1)/lq.limit)
	pageValues := func(n int) url.Values {
		return with(map[string]string{"page": strconv.Itoa(n), "limit": limit})
	}
	links.first = pageValues(1)
	links.last = pageValues(lastPage)
	if lq.page > 1 {
		links.prev = pageValues(min(lq.page-1, lastPage))
	}
	if lq.page < lastPage {
		links.next = pageValues(lq.page + 1)
	}
	start := min((lq.page-1)*lq.limit, len(items))
	end := min(start+lq.limit, len(items))
	return items[start:end], links, "", nil
}

func setPageHeaders(w http.ResponseWriter, r *http.Request, total int, links pageLinks, nextCursor string) {
	h := w.Header()
	h.Set("X-Total-Count", strconv.Itoa(total))
	if nextCursor != "" {
		h.Set("X-Next-Cursor", nextCursor)
	}
	var parts []string
	for _, l := range []struct {
		rel    string
		values url.Values
	}{{"first", links.first}, {"prev", links.prev}, {"next", links.next}, {"last", links.last}} {
		if l.values != nil {
			parts = append(parts, fmt.Sprintf(`<%s>; rel="%s"`, pageURL(r, l.values), l.rel))
		}
	}
	if len(parts) > 0 {
		h.Set("Link", strings.Join(parts, ", "))
	}
}

func pageURL(r *http.Request, values url.Values) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	u := url.URL{Scheme: scheme, Host: r.Host, Path: r.URL.Path, RawQuery: values.Encode()}
	return u.String()
}
