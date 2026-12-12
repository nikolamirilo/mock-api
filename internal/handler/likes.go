package handler

import "net/http"

// @Summary	List likes
// @Tags		likes
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path	string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Success	200		{array}	model.Like
// @Router		/{format}/likes [get]
func (h *Handler) ListLikes(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "likes", "like", h.store.Likes.All())
}

// @Summary	Get a like by ID
// @Tags		likes
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param		id		path		int		true	"Like ID"
// @Success	200		{object}	model.Like
// @Failure	400		{object}	ErrorResponse
// @Failure	404		{object}	ErrorResponse
// @Router		/{format}/likes/{id} [get]
func (h *Handler) GetLike(w http.ResponseWriter, r *http.Request) {
	writeItem(w, r, "like", h.store.Likes.Get)
}

// @Summary		Create a like
// @Description	The body can be JSON, XML or YAML (set Content-Type). Omit id to get the next free one. Sends a like.created webhook event.
// @Tags			likes
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string		true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			body	body		model.Like	true	"Like to create"
// @Success		201		{object}	model.Like
// @Header			201		{string}	Location		"URL of the created like"
// @Failure		400		{object}	ErrorResponse	"Malformed body"
// @Failure		409		{object}	ErrorResponse	"Conflict: user already likes the post, or id already taken"
// @Failure		415		{object}	ErrorResponse	"Unsupported Content-Type"
// @Failure		422		{object}	ErrorResponse	"Validation failed"
// @Router			/{format}/likes [post]
func (h *Handler) CreateLike(w http.ResponseWriter, r *http.Request) {
	create(h, w, r, h.likes)
}

// @Summary		Replace a like
// @Description	Full replacement; createdAt is kept. Sends a like.updated webhook event.
// @Tags			likes
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string		true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int			true	"Like ID"
// @Param			body	body		model.Like	true	"New like"
// @Success		200		{object}	model.Like
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Failure		409		{object}	ErrorResponse
// @Failure		415		{object}	ErrorResponse
// @Failure		422		{object}	ErrorResponse
// @Router			/{format}/likes/{id} [put]
func (h *Handler) ReplaceLike(w http.ResponseWriter, r *http.Request) {
	replace(h, w, r, h.likes)
}

// @Summary		Delete a like
// @Description	Sends a like.deleted webhook event with the deleted like as data.
// @Tags			likes
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path	string	true	"Format used for error responses"	Enums(json, xml, csv, yaml)
// @Param			id		path	int		true	"Like ID"
// @Success		204
// @Failure		400	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/{format}/likes/{id} [delete]
func (h *Handler) DeleteLike(w http.ResponseWriter, r *http.Request) {
	remove(h, w, r, h.likes)
}
