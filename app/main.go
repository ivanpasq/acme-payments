// payments is a tiny service that shows which release runs where, and whether
// it can still take a payment.
package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
)

// version is set at build time: -ldflags "-X main.version=2.2.0".
var version = "dev"

type status struct {
	Version string
	Stage   string
	Region  string
	Refunds string
	Error   error
}

// pay is the one thing this service must do.
func pay() error {
	return nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>payments {{.Version}} @ {{.Stage}}</title>
<meta http-equiv="refresh" content="2">
<style>
 body{margin:0;height:100vh;display:flex;align-items:center;justify-content:center;
      font-family:system-ui,sans-serif;color:#fff;background:{{if .Error}}#b91c1c{{else}}#15803d{{end}}}
 .card{text-align:center}
 h1{font-size:4rem;margin:0} h2{font-size:2.2rem;font-weight:500;margin:.8rem 0} p{font-size:1.4rem;margin:.4rem 0}
</style></head>
<body><div class="card">
 <h1>Payments Service - Version {{.Version}}</h1>
 <h2>{{if .Error}}Payments failing{{else}}Payments working{{end}}</h2>
 {{with .Error}}<p>{{.}}</p>{{end}}
	<p>Stage: {{.Stage}} · Region: {{.Region}}</p>
	<p>Refunds: {{.Refunds}}</p>
</div></body></html>`))

func main() {
	mux := http.NewServeMux()

	// Health only says that the process is up, so a broken payment
	// does not stop the deployment. The test after the deployment catches it.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("/api/pay", func(w http.ResponseWriter, _ *http.Request) {
		if err := pay(); err != nil {
			http.Error(w, "payment failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("payment accepted\n"))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		page.Execute(w, status{
			Version: version,
			Stage:   env("STAGE", "local"),
			Region:  env("REGION", "local"),
			// The same setting in every stage, from config/app.yaml.
			Refunds: env("REFUNDS", "disabled"),
			Error:   pay(),
		})
	})

	addr := ":" + env("PORT", "8080")
	log.Printf("payments %s listening on %s", version, addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
