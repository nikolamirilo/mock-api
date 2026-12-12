package handler

import "net/http"

// @Summary	List messages
// @Tags		messages
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path	string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Success	200		{array}	model.Message
// @Router		/{format}/messages [get]
func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "messages", "message", h.store.Messages.All())
}

// @Summary	Get a message by ID
// @Tags		messages
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param		id		path		int		true	"Message ID"
// @Success	200		{object}	model.Message
// @Failure	400		{object}	ErrorResponse
// @Failure	404		{object}	ErrorResponse
// @Router		/{format}/messages/{id} [get]
func (h *Handler) GetMessage(w http.ResponseWriter, r *http.Request) {
	writeItem(w, r, "message", h.store.Messages.Get)
}

// @Summary		Create a message
// @Description	The body can be JSON, XML or YAML (set Content-Type). Omit id to get the next free one. Sends a message.created webhook event.
// @Tags			messages
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string			true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			body	body		model.Message	true	"Message to create"
// @Success		201		{object}	model.Message
// @Header			201		{string}	Location		"URL of the created message"
// @Failure		400		{object}	ErrorResponse	"Malformed body"
// @Failure		409		{object}	ErrorResponse	"Conflict: id already taken"
// @Failure		415		{object}	ErrorResponse	"Unsupported Content-Type"
// @Failure		422		{object}	ErrorResponse	"Validation failed"
// @Router			/{format}/messages [post]
func (h *Handler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	create(h, w, r, h.messages)
}

// @Summary		Replace a message
// @Description	Full replacement; createdAt is kept. Sends a message.updated webhook event.
// @Tags			messages
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string			true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int				true	"Message ID"
// @Param			body	body		model.Message	true	"New message"
// @Success		200		{object}	model.Message
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Failure		409		{object}	ErrorResponse
// @Failure		415		{object}	ErrorResponse
// @Failure		422		{object}	ErrorResponse
// @Router			/{format}/messages/{id} [put]
func (h *Handler) ReplaceMessage(w http.ResponseWriter, r *http.Request) {
	replace(h, w, r, h.messages)
}

// @Summary		Delete a message
// @Description	Sends a message.deleted webhook event with the deleted message as data.
// @Tags			messages
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path	string	true	"Format used for error responses"	Enums(json, xml, csv, yaml)
// @Param			id		path	int		true	"Message ID"
// @Success		204
// @Failure		400	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/{format}/messages/{id} [delete]
func (h *Handler) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	remove(h, w, r, h.messages)
}
