package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/nikolamirilo/mock-api/internal/model"
	"github.com/nikolamirilo/mock-api/internal/render"
	"github.com/nikolamirilo/mock-api/internal/store"
)

// @Summary	List webhooks
// @Tags		webhooks
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path	string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Success	200		{array}	model.Webhook
// @Router		/{format}/webhooks [get]
func (h *Handler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "webhooks", "webhook", h.store.Webhooks.All(), h.store.Webhooks.ID)
}

// @Summary	Get a webhook by ID
// @Tags		webhooks
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param		id		path		int		true	"Webhook ID"
// @Success	200		{object}	model.Webhook
// @Failure	400		{object}	ErrorResponse
// @Failure	404		{object}	ErrorResponse
// @Router		/{format}/webhooks/{id} [get]
func (h *Handler) GetWebhook(w http.ResponseWriter, r *http.Request) {
	writeItem(w, r, "webhook", h.store.Webhooks.Get)
}

// @Summary		Subscribe a URL to events
// @Description	Events are POSTed as signed JSON to url. events filters them ("post.created", "post.*", "*"); empty means all. Omit secret to have one generated.
// @Tags			webhooks
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string			true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			body	body		model.Webhook	true	"Subscription"
// @Success		201		{object}	model.Webhook
// @Failure		400		{object}	ErrorResponse
// @Failure		409		{object}	ErrorResponse
// @Failure		415		{object}	ErrorResponse
// @Failure		422		{object}	ErrorResponse
// @Router			/{format}/webhooks [post]
func (h *Handler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	create(h, w, r, h.webhooks)
}

// @Summary		Replace a webhook
// @Description	Omit secret to keep the current one.
// @Tags			webhooks
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string			true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int				true	"Webhook ID"
// @Param			body	body		model.Webhook	true	"Subscription"
// @Success		200		{object}	model.Webhook
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Failure		415		{object}	ErrorResponse
// @Failure		422		{object}	ErrorResponse
// @Router			/{format}/webhooks/{id} [put]
func (h *Handler) ReplaceWebhook(w http.ResponseWriter, r *http.Request) {
	replace(h, w, r, h.webhooks)
}

// @Summary	Delete a webhook
// @Tags		webhooks
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path	string	true	"Format used for error responses"	Enums(json, xml, csv, yaml)
// @Param		id		path	int		true	"Webhook ID"
// @Success	204
// @Failure	400	{object}	ErrorResponse
// @Failure	404	{object}	ErrorResponse
// @Router		/{format}/webhooks/{id} [delete]
func (h *Handler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	remove(h, w, r, h.webhooks)
}

// @Summary		Send a test event
// @Description	Sends a "ping" event to the webhook right away, whatever its events filter. Check the result with the deliveries endpoint.
// @Tags			webhooks
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int		true	"Webhook ID"
// @Success		202		{object}	model.Webhook
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Router			/{format}/webhooks/{id}/ping [post]
func (h *Handler) PingWebhook(w http.ResponseWriter, r *http.Request) {
	hook, f, ok := h.webhookFromPath(w, r)
	if !ok {
		return
	}
	if h.hooks != nil {
		h.hooks.Send(hook, "ping", map[string]int{"webhookId": hook.ID})
	}
	writeHeader(w, f, http.StatusAccepted)
	logWriteError(f.WriteItem(w, "webhook", hook))
}

// @Summary		List delivery attempts
// @Description	The last 50 delivery attempts for the webhook, newest first.
// @Tags			webhooks
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int		true	"Webhook ID"
// @Success		200		{array}		model.Delivery
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Router			/{format}/webhooks/{id}/deliveries [get]
func (h *Handler) ListWebhookDeliveries(w http.ResponseWriter, r *http.Request) {
	hook, _, ok := h.webhookFromPath(w, r)
	if !ok {
		return
	}
	var deliveries []model.Delivery
	if h.hooks != nil {
		deliveries = h.hooks.Deliveries(hook.ID)
	}
	writeList(w, r, "deliveries", "delivery", deliveries, func(d model.Delivery) int { return d.ID })
}

func (h *Handler) webhookFromPath(w http.ResponseWriter, r *http.Request) (model.Webhook, render.Format, bool) {
	f, ok := format(w, r)
	if !ok {
		return model.Webhook{}, nil, false
	}
	id, ok := pathID(w, r, f)
	if !ok {
		return model.Webhook{}, nil, false
	}
	hook, err := h.store.Webhooks.Get(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, f, http.StatusNotFound, fmt.Sprintf("webhook %d not found", id))
		return model.Webhook{}, nil, false
	}
	return hook, f, true
}
