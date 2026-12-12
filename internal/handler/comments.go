package handler

import "net/http"

// @Summary		List comments
// @Description	Filter by any field of the item, for example ?userId=1. Repeat a filter (?userId=1&userId=3) to match any of its values. Page with page and limit, or with cursor and limit.
// @Tags			comments
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format		path		string	true	"Response format"							Enums(json, xml, csv, yaml)
// @Param			page		query		int		false	"Page number, starting at 1"				minimum(1)
// @Param			limit		query		int		false	"Items per page (default 10 when paging)"	minimum(1)	maximum(100)
// @Param			cursor		query		string	false	"Cursor from X-Next-Cursor; send an empty value for the first page"
// @Param			delay		query		string	false	"Wait before responding: milliseconds (500) or a duration (500ms, 2s), max 30s"
// @Param			status		query		int		false	"Fail with this status (400-599). Without fail_rate it fails every time"
// @Param			fail_rate	query		number	false	"Probability (0-1) of failing with status, or 500 when status is not set"
// @Param			retry_after	query		int		false	"Retry-After seconds on a simulated failure (default 5 for 429)"
// @Success		200			{array}		model.Comment
// @Header			200			{int}		X-Total-Count	"Number of items that match the filters"
// @Header			200			{string}	Link			"first, prev, next and last page URLs (RFC 8288)"
// @Header			200			{string}	X-Next-Cursor	"Cursor for the next page, when paging by cursor"
// @Failure		400			{object}	ErrorResponse
// @Failure		429			{object}	ErrorResponse	"Simulated (status=429)"
// @Failure		500			{object}	ErrorResponse	"Simulated (status or fail_rate)"
// @Router			/{format}/comments [get]
func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "comments", "comment", h.store.Comments.All(), h.store.Comments.ID)
}

// @Summary	Get a comment by ID
// @Tags		comments
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format		path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param		id			path		int		true	"Comment ID"
// @Param		delay		query		string	false	"Wait before responding: milliseconds (500) or a duration (500ms, 2s), max 30s"
// @Param		status		query		int		false	"Fail with this status (400-599). Without fail_rate it fails every time"
// @Param		fail_rate	query		number	false	"Probability (0-1) of failing with status, or 500 when status is not set"
// @Param		retry_after	query		int		false	"Retry-After seconds on a simulated failure (default 5 for 429)"
// @Success	200			{object}	model.Comment
// @Failure	400			{object}	ErrorResponse
// @Failure	404			{object}	ErrorResponse
// @Failure	429			{object}	ErrorResponse	"Simulated (status=429)"
// @Failure	500			{object}	ErrorResponse	"Simulated (status or fail_rate)"
// @Router		/{format}/comments/{id} [get]
func (h *Handler) GetComment(w http.ResponseWriter, r *http.Request) {
	writeItem(w, r, "comment", h.store.Comments.Get)
}

// @Summary		Create a comment
// @Description	The body can be JSON, XML or YAML (set Content-Type). Omit id to get the next free one. Sends a comment.created webhook event.
// @Tags			comments
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string			true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			body	body		model.Comment	true	"Comment to create"
// @Success		201		{object}	model.Comment
// @Header			201		{string}	Location		"URL of the created comment"
// @Failure		400		{object}	ErrorResponse	"Malformed body"
// @Failure		409		{object}	ErrorResponse	"Conflict: id already taken"
// @Failure		415		{object}	ErrorResponse	"Unsupported Content-Type"
// @Failure		422		{object}	ErrorResponse	"Validation failed"
// @Router			/{format}/comments [post]
func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	create(h, w, r, h.comments)
}

// @Summary		Replace a comment
// @Description	Full replacement; createdAt is kept. Sends a comment.updated webhook event.
// @Tags			comments
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string			true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int				true	"Comment ID"
// @Param			body	body		model.Comment	true	"New comment"
// @Success		200		{object}	model.Comment
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Failure		409		{object}	ErrorResponse
// @Failure		415		{object}	ErrorResponse
// @Failure		422		{object}	ErrorResponse
// @Router			/{format}/comments/{id} [put]
func (h *Handler) ReplaceComment(w http.ResponseWriter, r *http.Request) {
	replace(h, w, r, h.comments)
}

// @Summary		Delete a comment
// @Description	Sends a comment.deleted webhook event with the deleted comment as data.
// @Tags			comments
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path	string	true	"Format used for error responses"	Enums(json, xml, csv, yaml)
// @Param			id		path	int		true	"Comment ID"
// @Success		204
// @Failure		400	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/{format}/comments/{id} [delete]
func (h *Handler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	remove(h, w, r, h.comments)
}
