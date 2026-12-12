package handler

import "net/http"

// @Summary	List comments
// @Tags		comments
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path	string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Success	200		{array}	model.Comment
// @Router		/{format}/comments [get]
func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "comments", "comment", h.store.Comments.All())
}

// @Summary	Get a comment by ID
// @Tags		comments
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param		id		path		int		true	"Comment ID"
// @Success	200		{object}	model.Comment
// @Failure	400		{object}	ErrorResponse
// @Failure	404		{object}	ErrorResponse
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
