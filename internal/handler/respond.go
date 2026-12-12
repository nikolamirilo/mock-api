package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/nikolamirilo/mock-api/internal/render"
	"github.com/nikolamirilo/mock-api/internal/store"
)

type ErrorResponse struct {
	Status  int    `json:"status" xml:"status" yaml:"status"`
	Message string `json:"message" xml:"message" yaml:"message"`
}

func (e ErrorResponse) CSVHeader() []string {
	return []string{"status", "message"}
}

func (e ErrorResponse) CSVRow() []string {
	return []string{strconv.Itoa(e.Status), e.Message}
}

func writeList[T render.Record](w http.ResponseWriter, r *http.Request, name, itemName string, c *store.Collection[T]) {
	writeItems(w, r, name, itemName, c.All(), c.ID)
}

// writeItems writes a filtered, paged list. id returns an item's ID for cursor paging.
func writeItems[T render.Record](w http.ResponseWriter, r *http.Request, name, itemName string, all []T, id func(T) int) {
	f, ok := format(w, r)
	if !ok {
		return
	}
	var zero T
	q := r.URL.Query()
	lq, err := parseListQuery(q, zero.CSVHeader())
	if err != nil {
		writeError(w, f, http.StatusBadRequest, err.Error())
		return
	}
	items := filter(all, lq.filters)
	page, links, nextCursor, err := paginate(items, lq, id, q)
	if err != nil {
		writeError(w, f, http.StatusBadRequest, err.Error())
		return
	}
	records := make([]render.Record, len(page))
	for i, item := range page {
		records[i] = item
	}
	setPageHeaders(w, r, len(items), links, nextCursor)
	writeHeader(w, f, http.StatusOK)
	logWriteError(f.WriteList(w, name, itemName, records))
}

func writeItem[T render.Record](w http.ResponseWriter, r *http.Request, name string, get func(id int) (T, error)) {
	f, ok := format(w, r)
	if !ok {
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, f, http.StatusBadRequest, "id must be an integer")
		return
	}
	item, err := get(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, f, http.StatusNotFound, fmt.Sprintf("%s %d not found", name, id))
		return
	}
	if err != nil {
		writeError(w, f, http.StatusInternalServerError, "internal server error")
		return
	}
	writeHeader(w, f, http.StatusOK)
	logWriteError(f.WriteItem(w, name, item))
}

func writeError(w http.ResponseWriter, f render.Format, status int, message string) {
	writeHeader(w, f, status)
	logWriteError(f.WriteItem(w, "error", ErrorResponse{Status: status, Message: message}))
}

func format(w http.ResponseWriter, r *http.Request) (render.Format, bool) {
	name := r.PathValue("format")
	f, ok := render.Lookup(name)
	if !ok {
		msg := fmt.Sprintf("unsupported format %q, use one of: %s", name, strings.Join(render.Names(), ", "))
		http.Error(w, msg, http.StatusNotFound)
	}
	return f, ok
}

func writeHeader(w http.ResponseWriter, f render.Format, status int) {
	w.Header().Set("Content-Type", f.ContentType())
	w.WriteHeader(status)
}

func logWriteError(err error) {
	if err != nil {
		slog.Error("write response", "err", err)
	}
}
