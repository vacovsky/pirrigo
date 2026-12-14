package pirri

import (
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/vacovsky/pirrigo/logging"
	"go.uber.org/zap"
)

// StartPirriWebApp starts the web server
func StartPirriWebApp() {
	defer WG.Done()
	for k, v := range protectedRoutes {
		// wrap each route and function in auth handler
		if strings.ToLower(os.Getenv("PIRRIGO_PASSWORD")) != "" {
			http.HandleFunc(k, basicAuth(v))
		} else {
			http.HandleFunc(k, enableCors(v))
		}
	}

	for k, v := range unprotectedRoutes {
		http.HandleFunc(k, v)
	}

	// static content does not require authentication
	http.HandleFunc("/static/", func(w http.ResponseWriter, r *http.Request) {
		(w).Header().Set("Access-Control-Allow-Origin", "*")
		(w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, PATCH, DELETE")
		(w).Header().Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept")
		http.ServeFile(w, r, r.URL.Path[1:])
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		(w).Header().Set("Access-Control-Allow-Origin", "*")
		(w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, PATCH, DELETE")
		(w).Header().Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept")
		// SPA fallback: serve the real file if it exists in the dist dir,
		// otherwise index.html so Angular client-side routing works.
		// (Serving index.html for everything would break .js/.css/assets.)
		SPAPath := "pirrigo-spa/dist/pirrigo-spa/"
		candidate := SPAPath + strings.TrimPrefix(r.URL.Path, "/")
		if r.URL.Path != "/" {
			if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() {
				http.ServeFile(w, r, candidate)
				return
			}
		}
		// index.html must revalidate or browsers pin users to stale builds;
		// hashed assets (main.*.js etc.) are safe to cache — they change name per build.
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, SPAPath+"index.html")
	})

	// routes to the login page if not authenticated, to the main /home otherwise
	http.HandleFunc("/login", loginAuth)

	// Host server
	webPort := os.Getenv("PIRRIGO_WEB_PORT")
	if webPort == "" {
		webPort = "80"
	}

	err := http.ListenAndServe(":"+webPort, nil)
	if err != nil {
		logging.Service().LogError("HTTP server failed", zap.String("error", err.Error()))
	}
}

func logTraffic() string {
	pc, _, _, _ := runtime.Caller(1)
	return runtime.FuncForPC(pc).Name()
}
