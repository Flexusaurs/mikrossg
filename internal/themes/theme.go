package theme

import (
	"embed"
	"html/template"
	"os"
	"path/filepath"
)

//go:embed ../../default_theme/templates/*.html
var defaultTemplates embed.FS

//go:embed ../../default_theme/static/*
var defaultStatic embed.FS

func LoadTemplates(page string) *template.Template {
	t := template.Must(template.ParseFS(defaultTemplates,
		"../default_theme/templates/base.html",
		"../default_theme/templates/"+page,
	))
	return t
}

func CopyStatic() {
	filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		return nil
	})

	entries, _ := defaultStatic.ReadDir("../../default_theme/static")
	for _, e := range entries {
		data, _ := defaultStatic.ReadFile("../../default_theme/static/" + e.Name())
		os.WriteFile(filepath.Join("public", e.Name()), data, 0644)
	}
}
