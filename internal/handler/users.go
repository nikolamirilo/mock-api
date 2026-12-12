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

// @Summary		Create a user
// @Description	The body can be JSON, XML or YAML (set Content-Type). Omit id to get the next free one. Sends a user.created webhook event.
// @Tags			users
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string		true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			body	body		model.User	true	"User to create"
// @Success		201		{object}	model.User
// @Header			201		{string}	Location		"URL of the created user"
// @Failure		400		{object}	ErrorResponse	"Malformed body"
// @Failure		409		{object}	ErrorResponse	"Conflict: username, email or id already taken"
// @Failure		415		{object}	ErrorResponse	"Unsupported Content-Type"
// @Failure		422		{object}	ErrorResponse	"Validation failed"
// @Router			/{format}/users [post]
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	create(h, w, r, h.users)
}

// @Summary		Replace a user
// @Description	Full replacement; createdAt is kept. Sends a user.updated webhook event.
// @Tags			users
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string		true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int			true	"User ID"
// @Param			body	body		model.User	true	"New user"
// @Success		200		{object}	model.User
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Failure		409		{object}	ErrorResponse
// @Failure		415		{object}	ErrorResponse
// @Failure		422		{object}	ErrorResponse
// @Router			/{format}/users/{id} [put]
func (h *Handler) ReplaceUser(w http.ResponseWriter, r *http.Request) {
	replace(h, w, r, h.users)
}

// @Summary		Delete a user
// @Description	Sends a user.deleted webhook event with the deleted user as data.
// @Tags			users
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path	string	true	"Format used for error responses"	Enums(json, xml, csv, yaml)
// @Param			id		path	int		true	"User ID"
// @Success		204
// @Failure		400	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/{format}/users/{id} [delete]
func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	remove(h, w, r, h.users)
}
