package handler

import "net/http"

// @Summary		List users
// @Description	Filter by any field of the item, for example ?userId=1. Repeat a filter (?userId=1&userId=3) to match any of its values. Page with page and limit, or with cursor and limit.
// @Tags			users
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string	true	"Response format"							Enums(json, xml, csv, yaml)
// @Param			page	query		int		false	"Page number, starting at 1"				minimum(1)
// @Param			limit	query		int		false	"Items per page (default 10 when paging)"	minimum(1)	maximum(100)
// @Param			cursor	query		string	false	"Cursor from X-Next-Cursor; send an empty value for the first page"
// @Success		200		{array}		model.User
// @Header			200		{int}		X-Total-Count	"Number of items that match the filters"
// @Header			200		{string}	Link			"first, prev, next and last page URLs (RFC 8288)"
// @Header			200		{string}	X-Next-Cursor	"Cursor for the next page, when paging by cursor"
// @Failure		400		{object}	ErrorResponse
// @Router			/{format}/users [get]
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "users", "user", h.store.Users)
}

// @Summary	Get a user by ID
// @Tags		users
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param		id		path		int		true	"User ID"
// @Success	200		{object}	model.User
// @Failure	400		{object}	ErrorResponse
// @Failure	404		{object}	ErrorResponse
// @Router		/{format}/users/{id} [get]
func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	writeItem(w, r, "user", h.store.Users.Get)
}
