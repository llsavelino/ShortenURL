package handlers

import (
	helpers "ShortedUrls/helpers"
	schemas "ShortedUrls/schemas"
	utilPack "ShortedUrls/utils"
	"net/http"
	"time"

	"github.com/skip2/go-qrcode"
)

// Gera QR Code dinâmico
// Gera QR Code dinâmico
func GenerateQRCode(rw http.ResponseWriter, req *http.Request) {

	alias := req.URL.Query().Get("alias")
	if alias == "" {
		helpers.JsonError(rw, http.StatusBadRequest, "Parâmetro 'alias' é obrigatório")
		return
	}

	entry, err := commit(&schemas.Store, alias)
	if err != nil {
		helpers.JsonError(rw, http.StatusNotFound, "Alias não encontrado")
		return
	}

	// Verifica expiração
	if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
		schemas.Store.Lock()
		delete(schemas.Store.M, alias)
		schemas.Store.Unlock()
		helpers.JsonError(rw, http.StatusGone, "Link expirado")
		return
	}

	originalUrl, err := utilPack.Decrypt(entry.Encrypted)
	if err != nil {
		helpers.JsonError(rw, http.StatusInternalServerError, "Falha ao descriptografar a URL")
		return
	}

	png, err := qrcode.Encode(originalUrl, qrcode.Medium, 256)
	if err != nil {
		helpers.JsonError(rw, http.StatusInternalServerError, "Erro ao gerar QR Code")
		return
	}

	rw.Header().Set("Content-Type", "image/png")
	rw.Write(png)
}
