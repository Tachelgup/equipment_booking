package handler

import (
	"html/template"
	"net/http"
	"path/filepath"

	appmiddleware "equipment-booking/internal/middleware"
)

type Renderer struct {
	templatesDir string
}

func NewRenderer(templatesDir string) *Renderer {
	return &Renderer{templatesDir: templatesDir}
}

type PageData struct {
	Title string
	User  any
	Flash *FlashMessage
	Data  any
}

func (r *Renderer) Render(w http.ResponseWriter, req *http.Request, page string, data PageData) {
	if user, ok := appmiddleware.CurrentUser(req); ok {
		data.User = user
	}
	data.Flash = popFlash(w, req)

	files := []string{
		filepath.Join(r.templatesDir, "layouts", "base.html"),
		filepath.Join(r.templatesDir, "pages", page),
	}

	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}
