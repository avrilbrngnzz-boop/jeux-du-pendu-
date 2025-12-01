package pendu

import (
	"html/template"
	"math/rand"
	"net/http"
	"time"
)

func Home(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("index.html"))

	tmpl.Execute(w, nil)
}

func StartGame(w http.ResponseWriter, r *http.Request) string {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return ""
	}

	var Mot = []string{"table", "soutien", "pringtemps", "salle", "accident", "casque"}
	rand.Seed(time.Now().UnixNano())
	index := rand.Intn(len(Mot))
	MotAleatoire := Mot[index]
	return MotAleatoire
}
