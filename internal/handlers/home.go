package handlers

import (
	"html/template"
	"log"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	//Parse and render the home template
	tmpl, err := template.ParseFiles("./internal/html/home.gohtml")
	if err != nil {
		log.Println("template error", err)
		http.Error(w, "template not found", http.StatusInternalServerError)
		return
	}

	//Execute template, writing HTML to response
	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Println("template execute error", err)
	}
}
