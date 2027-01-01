// Package blogreader renders Post values into HTML output writers.
package blogreader

import (
	"embed"
	"html/template"
	"io"
)

type Post struct {
	Title, Description, Body string
	Tags                     []string
}

// embedding a filesystem means being able to load multiple templates and combine them freely
var (
	//go:embed "templates/*"
	postTemplate embed.FS
)

func Reader(w io.Writer, p Post) error {
	templ, err := template.ParseFS(postTemplate, "templates/*.gohtml")
	if err != nil {
		return err
	}

	return templ.Execute(w, p)
}
