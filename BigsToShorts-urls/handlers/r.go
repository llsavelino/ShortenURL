package handlers

import (
	"C"
	helpers "ShortedUrls/helpers"
	schemas "ShortedUrls/schemas"
	utilPack "ShortedUrls/utils"

	"fmt"
	"net/http"
	"strings"
	"time"
)

// ------------------- HANDLERS -------------------

func RedirectToOriginalUrl(
	rw http.ResponseWriter, req *http.Request) {

	shortUrlID := strings.TrimPrefix(req.URL.Path, "/")
	if path := req.URL.Path; !strings.HasPrefix(path, "/") || simcond(shortUrlID) {
		helpers.JsonError(rw, http.StatusNotFound, "Caminho inválido")
		return
	}

	entry, err := commit(&schemas.Store, shortUrlID)
	if err != nil {
		helpers.JsonError(rw, http.StatusNotFound, err.Error())
		return
	}

	var e, cip string

	// Expiração
	if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
		schemas.Store.Lock()
		delete(schemas.Store.M, shortUrlID)
		schemas.Store.Unlock()
		helpers.JsonError(rw, http.StatusGone, "Link expirado")
		return
	}

	e = entry.Encrypted
	cip = entry.CreatorIP

	if e == "" || cip == "" {
		helpers.JsonError(rw, http.StatusInternalServerError, "Dados corrompidos")
		return
	}

	originalUrl, err := utilPack.Decrypt(e)
	if err != nil {
		helpers.JsonError(rw, http.StatusInternalServerError, "Falha ao descriptografar a URL")
		return
	}

	// Cabeçalho extra para auditoria
	rw.Header().Set("X-Shortener-Info", fmt.Sprintf("created_by=%s; alias=%s", cip, shortUrlID))
	rw.Header().Set("Cache-Control", "no-store")
	http.Redirect(rw, req, originalUrl, http.StatusFound)
}
