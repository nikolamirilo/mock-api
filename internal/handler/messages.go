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
