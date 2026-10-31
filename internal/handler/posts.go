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
