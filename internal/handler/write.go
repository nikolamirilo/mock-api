package handler

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/nikolamirilo/mock-api/internal/render"
	"github.com/nikolamirilo/mock-api/internal/store"
)

const maxBodyBytes = 1 << 20

// resource describes how one collection is written to.
type resource[T render.Record] struct {
	name   string // singular, used in messages, XML root and event names ("post.created")
	plural string // path segment
	items  *store.Collection[T]
	// validate returns one message per invalid field; any message makes the request a 422.
	validate func(T) []string
	// prepare fills server-managed fields. old is nil on create.
	prepare func(item T, old *T, now time.Time) T
	// silent resources do not publish webhook events.
	silent bool
}

func create[T render.Record](h *Handler, w http.ResponseWriter, r *http.Request, res resource[T]) {
	f, ok := format(w, r)
	if !ok {
		return
	}
	var item T
	if !decodeBody(w, r, f, &item) {
		return
	}
	if errs := res.validate(item); len(errs) > 0 {
		writeError(w, f, http.StatusUnprocessableEntity, "validation failed: "+strings.Join(errs, "; "))
		return
	}
	created, err := res.items.Create(res.prepare(item, nil, h.now()))
	if errors.Is(err, store.ErrConflict) {
		writeError(w, f, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, f, http.StatusInternalServerError, "internal server error")
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/%s/%s/%d", r.PathValue("format"), res.plural, res.items.ID(created)))
	writeHeader(w, f, http.StatusCreated)
	logWriteError(f.WriteItem(w, res.name, created))
	if !res.silent {
		h.publish(res.name+".created", created)
	}
}

func replace[T render.Record](h *Handler, w http.ResponseWriter, r *http.Request, res resource[T]) {
	f, ok := format(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, f)
	if !ok {
		return
	}
	if _, err := res.items.Get(id); errors.Is(err, store.ErrNotFound) {
		writeError(w, f, http.StatusNotFound, fmt.Sprintf("%s %d not found", res.name, id))
		return
	}
	var item T
	if !decodeBody(w, r, f, &item) {
		return
	}
	errs := res.validate(item)
	if bodyID := res.items.ID(item); bodyID != 0 && bodyID != id {
		errs = append(errs, fmt.Sprintf("id in body (%d) does not match id in path (%d)", bodyID, id))
	}
	if len(errs) > 0 {
		writeError(w, f, http.StatusUnprocessableEntity, "validation failed: "+strings.Join(errs, "; "))
		return
	}
	now := h.now()
	updated, err := res.items.Replace(id, func(old T) T { return res.prepare(item, &old, now) })
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, f, http.StatusNotFound, fmt.Sprintf("%s %d not found", res.name, id))
		return
	case errors.Is(err, store.ErrConflict):
		writeError(w, f, http.StatusConflict, err.Error())
		return
	case err != nil:
		writeError(w, f, http.StatusInternalServerError, "internal server error")
		return
	}
	writeHeader(w, f, http.StatusOK)
	logWriteError(f.WriteItem(w, res.name, updated))
	if !res.silent {
		h.publish(res.name+".updated", updated)
	}
}

func remove[T render.Record](h *Handler, w http.ResponseWriter, r *http.Request, res resource[T]) {
	f, ok := format(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, f)
	if !ok {
		return
	}
	deleted, err := res.items.Delete(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, f, http.StatusNotFound, fmt.Sprintf("%s %d not found", res.name, id))
		return
	}
	if err != nil {
		writeError(w, f, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
	if !res.silent {
		h.publish(res.name+".deleted", deleted)
	}
}

func pathID(w http.ResponseWriter, r *http.Request, f render.Format) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, f, http.StatusBadRequest, "id must be an integer")
		return 0, false
	}
	return id, true
}

// decodeBody reads a JSON, XML or YAML body, chosen by the request Content-Type
// (JSON when it is missing). It writes a 400 or 415 error and returns false on failure.
func decodeBody(w http.ResponseWriter, r *http.Request, f render.Format, dst any) bool {
	var decode func([]byte, any) error
	mediaType := "application/json"
	if ct := r.Header.Get("Content-Type"); ct != "" {
		mt, _, err := mime.ParseMediaType(ct)
		if err != nil {
			writeError(w, f, http.StatusUnsupportedMediaType, fmt.Sprintf("invalid Content-Type %q", ct))
			return false
		}
		mediaType = mt
	}
	switch mediaType {
	case "application/json":
		decode = json.Unmarshal
	case "application/xml", "text/xml":
		decode = xml.Unmarshal
	case "application/yaml", "application/x-yaml", "text/yaml":
		decode = yaml.Unmarshal
	default:
		writeError(w, f, http.StatusUnsupportedMediaType,
			fmt.Sprintf("unsupported Content-Type %q, send application/json, application/xml or application/yaml", mediaType))
		return false
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeError(w, f, http.StatusRequestEntityTooLarge, fmt.Sprintf("request body is larger than %d bytes", maxBodyBytes))
		return false
	case err != nil:
		writeError(w, f, http.StatusBadRequest, "could not read request body")
		return false
	case len(strings.TrimSpace(string(body))) == 0:
		writeError(w, f, http.StatusBadRequest, "request body is required")
		return false
	}
	if err := decode(body, dst); err != nil {
		writeError(w, f, http.StatusBadRequest, "invalid request body: "+err.Error())
		return false
	}
	return true
}
