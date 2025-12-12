package main

import (
	"fmt"
	"net/http"

	"f1-api/controllers"
	"f1-api/models"
)

func registerRoutes() {
	controllers.Teams = append(controllers.Teams,
		models.Team{Name: "Mercedes", Drivers: []string{"Hamilton", "Russell"}},
		models.Team{Name: "Red Bull", Drivers: []string{"Verstappen", "Perez"}},
	)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")

		fmt.Fprintln(w, `
            <html>
                <head><title>F1 API</title></head>
                <body style="font-family: Arial;">
                    <h1>Welcome to the F1 API</h1>
                    <p>Available routes:</p>
                    <ul>
                        <li><a href="/teams">/teams</a> - List all F1 teams</li>
                    </ul>
                </body>
            </html>
        `)
	})

	http.HandleFunc("/teams", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html")

			fmt.Fprintln(w, `<html><body style="font-family: Arial;">`)
			fmt.Fprintln(w, "<h1>F1 Teams</h1><ul>")

			for _, team := range controllers.Teams {
				fmt.Fprintf(w, "<li><strong>%s</strong> — Drivers: %s, %s</li>",
					team.Name, team.Drivers[0], team.Drivers[1])
			}

			fmt.Fprintln(w, `</ul>
                <p><a href="/">Back to Home</a></p>
                </body></html>`)

			return
		}

		if r.Method == http.MethodPost {
			controllers.AddTeam(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})
}
