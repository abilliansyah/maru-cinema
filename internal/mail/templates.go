package mail

import (
	"bytes"
	"embed"
	"html/template"
)

//go:embed templates/*.html
var templateFS embed.FS

var htmlTemplates = template.Must(template.ParseFS(templateFS, "templates/*.html"))

type linkEmailData struct {
	Name string
	Link string
}

type emailChangedData struct {
	Name     string
	NewEmail string
}

type noticeEmailData struct {
	Name string
}

func renderHTML(templateName string, data any) (string, error) {
	var buf bytes.Buffer
	if err := htmlTemplates.ExecuteTemplate(&buf, templateName, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
