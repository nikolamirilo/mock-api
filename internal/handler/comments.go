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
