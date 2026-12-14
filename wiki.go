///go:build ignore

package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

type Page struct {
	Title string
	Body  []byte
}

func (p *Page) save() error {
	filename := p.Title + ".txt"
	return os.WriteFile(filename, p.Body, 0600)
}

func loadPage(title string) (*Page, error) {
	filename := title + ".txt"
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	return &Page{Title: title, Body: body}, nil
}

func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	t, _ := template.ParseFiles(tmpl + ".html")
	t.Execute(w, p)
}

var view_prefix string = "/view/"
var edit_prefix string = "/edit/"
var save_prefix string = "/save/"

func viewHandler(w http.ResponseWriter, r *http.Request) {
	pos := len(view_prefix)
	title := r.URL.Path[pos:]

	p, err := loadPage(title)
	if err != nil {
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	}

	renderTemplate(w, "view", p)
	// fmt.Fprintf(w, "<h1>%s</h1><div>%s</div>", p.Title, p.Body)
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	pos := len(edit_prefix)
	title := r.URL.Path[pos:]

	p, err := loadPage(title)
	if err != nil {
		p = &Page{Title: title}
	}

	renderTemplate(w, "edit", p)

	// fmt.Fprintf(w, "<h1>Editing %s</h1>"+
	// 	"<form action=\"/save/%s\" method=\"POST\">"+
	// 	"<textarea name=\"body\">%s</textarea><br>"+
	// 	"<input type=\"submit\" value=\"Save\">"+
	// 	"</form>",
	// 	p.Title, p.Title, p.Body)
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	pos := len("/save/")
	title := r.URL.Path[pos:]
	body := r.FormValue("body")

	p := &Page{
		Title: title,
		Body:  []byte(body)}
	p.save()

	http.Redirect(w, r, "/view/"+title, http.StatusFound)
}

func main() {
	p1 := &Page{
		Title: "TestPage2",
		Body:  []byte("This is a sample Page 2.")}
	p1.save()

	p2, _ := loadPage("TestPage2")
	p2_str := string(p2.Body)
	fmt.Println(p2_str)

	http.HandleFunc(view_prefix, viewHandler)
	http.HandleFunc(edit_prefix, editHandler)
	http.HandleFunc(save_prefix, saveHandler)

	err := http.ListenAndServe(":8080", nil)

	log.Fatal(err)
}
