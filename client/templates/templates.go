package templates

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed *.html
var views embed.FS

// TemplateManager contient l'ensemble des templates chargés en mémoire.
type TemplateManager struct {
	templates *template.Template
}

// NewTemplatesManager construit un TemplateManager et charge les templates.
func NewTemplatesManager() *TemplateManager {
	tm := &TemplateManager{}
	tm.load()
	return tm
}

// load charge tous les fichiers HTML embarqués dans le binaire.
func (tm *TemplateManager) load() {
	loadedTemplates, loadedTemplatesErr := template.ParseFS(views, "*.html")
	if loadedTemplatesErr != nil {
		log.Fatalf("Erreur template - %s", loadedTemplatesErr.Error())
		return
	}
	tm.templates = loadedTemplates
	log.Printf("Template - Templates chargés : %s", tm.templates.DefinedTemplates())
}

// RenderTemplate exécute le template demandé et envoie le résultat HTTP au client.
func (tm *TemplateManager) RenderTemplate(w http.ResponseWriter, r *http.Request, name string, data interface{}) {
	var buffer bytes.Buffer
	if tm.templates == nil {
		http.Error(w, "Templates non initialises", http.StatusInternalServerError)
		return
	}

	cookie, err := r.Cookie("access_token")
	view := struct {
		Data     any
		SignedIn bool
	}{Data: data, SignedIn: err == nil && cookie.Value != ""}
	errRender := tm.templates.ExecuteTemplate(&buffer, name, view)
	if errRender != nil {
		http.Error(w, "Erreur lors du chargement du template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buffer.WriteTo(w)
}
