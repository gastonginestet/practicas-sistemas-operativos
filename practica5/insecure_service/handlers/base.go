package handlers

import (
	"html/template"
	"strings"
)

const htmlTemplate = `
<!DOCTYPE html>
<html lang="en" data-theme="light">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>{{ .HeadTitle }}</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bulma@1.0.4/css/bulma.min.css">
</head>
<body>

  <!-- Header -->
  <header class="has-background-primary p-2">
    <h1 class="title has-text-white">{{ .Title }}</h1>
  </header>

  <!-- Cuerpo: Sidebar + Contenido -->
  <div class="columns m-0" class="has-background-primary" style="min-height: calc(100vh - 128px);">
    
    <!-- Sidebar -->
    <aside class="column menu has-background-primary is-2 p-2 is-flex is-align-content-center">
      <ul class="menu-list">
      {{range .MenuItems}}
        <li><a class="has-background-primary has-text-white" href="{{.URL}}">{{.Text}}</a></li>
      {{end}}
      </ul>
    </aside>

    <!-- Contenido principal -->
    <main class="column p-4 has-background-white">
      {{ .Content }}
    </main>
	</div>
  </body>
</html>
`

type Link struct {
	Text string
	URL  string
}

type Page struct {
	HeadTitle string
	Title     string
	MenuItems []Link
	Content   template.HTML
	Footer    string
}

func RenderTemplate(title string, content template.HTML) (string, error) {
	tmpl, err := template.New("page").Parse(htmlTemplate)
	if err != nil {
		return "", err
	}

	menuItems := []Link{
		{"Home", "/"},
		{"Recursos", "/resources/"},
		{"Memoria", "/mem/"},
	}

	page := Page{
		HeadTitle: "Insecure Service",
		Title:     title,
		MenuItems: menuItems,
		Content:   content,
		Footer:    "SO Info UNLP",
	}

	var renderedPage strings.Builder
	err = tmpl.Execute(&renderedPage, page)
	if err != nil {
		return "", err
	}

	return renderedPage.String(), nil
}
