package route

import (
	"fmt"

	"github.com/metacubex/mihomo/component/updater"
	"github.com/metacubex/mihomo/log"

	"github.com/metacubex/chi"
	"github.com/metacubex/chi/render"
	"github.com/metacubex/http"
)

func upgradeRouter() http.Handler {
	r := chi.NewRouter()
	r.Post("/ui", updateUI)
	if !embedMode { // disallow upgrade core/geo in embed mode
		r.Post("/", upgradeCore)
		r.Post("/geo", updateGeoDatabases)
	}
	return r
}

func upgradeCore(w http.ResponseWriter, r *http.Request) {
	log.Warnln("core self-update is disabled in this build (taproom-slim)")
	render.Status(r, http.StatusForbidden)
	render.JSON(w, r, newError("core self-update is disabled in this build (taproom-slim)"))
}

func updateUI(w http.ResponseWriter, r *http.Request) {
	err := updater.DefaultUiUpdater.DownloadUI()
	if err != nil {
		log.Warnln("%s", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, newError(fmt.Sprintf("%s", err)))
		return
	}

	render.JSON(w, r, render.M{"status": "ok"})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
