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
