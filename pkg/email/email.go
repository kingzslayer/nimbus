package email

import (
	"bytes"
	"html/template"
	"io/fs"
)

type Renderer struct {
	templates *template.Template
}

func New(fsys fs.FS, patterns ...string) (*Renderer, error) {
	templates, err := template.ParseFS(fsys, patterns...)
	if err != nil {
		return nil, err
	}
	return &Renderer{templates: templates}, nil
}

func (r *Renderer) Render(name string, data any) (string, error) {
	var buf bytes.Buffer
	if err := r.templates.ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
