package handler

import "net/http"

// @Summary	List posts
// @Tags		posts
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path	string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Success	200		{array}	model.Post
// @Router		/{format}/posts [get]
func (h *Handler) ListPosts(w http.ResponseWriter, r *http.Request) {
	writeList(w, r, "posts", "post", h.store.Posts.All())
}

// @Summary	Get a post by ID
// @Tags		posts
// @Produce	application/json,application/xml,text/csv,application/yaml
// @Param		format	path		string	true	"Response format"	Enums(json, xml, csv, yaml)
// @Param		id		path		int		true	"Post ID"
// @Success	200		{object}	model.Post
// @Failure	400		{object}	ErrorResponse
// @Failure	404		{object}	ErrorResponse
// @Router		/{format}/posts/{id} [get]
func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	writeItem(w, r, "post", h.store.Posts.Get)
}

// @Summary		Create a post
// @Description	The body can be JSON, XML or YAML (set Content-Type). Omit id to get the next free one. Sends a post.created webhook event.
// @Tags			posts
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string		true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			body	body		model.Post	true	"Post to create"
// @Success		201		{object}	model.Post
// @Header			201		{string}	Location		"URL of the created post"
// @Failure		400		{object}	ErrorResponse	"Malformed body"
// @Failure		409		{object}	ErrorResponse	"Conflict: id already taken"
// @Failure		415		{object}	ErrorResponse	"Unsupported Content-Type"
// @Failure		422		{object}	ErrorResponse	"Validation failed"
// @Router			/{format}/posts [post]
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	create(h, w, r, h.posts)
}

// @Summary		Replace a post
// @Description	Full replacement; createdAt is kept. Sends a post.updated webhook event.
// @Tags			posts
// @Accept			application/json,application/xml,application/yaml
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path		string		true	"Response format"	Enums(json, xml, csv, yaml)
// @Param			id		path		int			true	"Post ID"
// @Param			body	body		model.Post	true	"New post"
// @Success		200		{object}	model.Post
// @Failure		400		{object}	ErrorResponse
// @Failure		404		{object}	ErrorResponse
// @Failure		409		{object}	ErrorResponse
// @Failure		415		{object}	ErrorResponse
// @Failure		422		{object}	ErrorResponse
// @Router			/{format}/posts/{id} [put]
func (h *Handler) ReplacePost(w http.ResponseWriter, r *http.Request) {
	replace(h, w, r, h.posts)
}

// @Summary		Delete a post
// @Description	Sends a post.deleted webhook event with the deleted post as data.
// @Tags			posts
// @Produce		application/json,application/xml,text/csv,application/yaml
// @Param			format	path	string	true	"Format used for error responses"	Enums(json, xml, csv, yaml)
// @Param			id		path	int		true	"Post ID"
// @Success		204
// @Failure		400	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/{format}/posts/{id} [delete]
func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	remove(h, w, r, h.posts)
}
