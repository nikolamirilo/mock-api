package handler

import "net/http"

// @Summary	List users
// @Tags		users
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path	string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Success	200		{array}	model.User
// @Router		/{format}/users [get]
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "users", "user", h.store.Users.All())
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
