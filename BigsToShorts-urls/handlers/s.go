package handlers

import (
	helpers "ShortedUrls/helpers"
	schemas "ShortedUrls/schemas"
	utilPack "ShortedUrls/utils"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/skip2/go-qrcode"
)

func ShortenUrl(rw http.ResponseWriter, req *http.Request) {

	originalUrl := req.URL.Query().Get("url")
	alias := req.URL.Query().Get("alias")   // obrigatório agora
	expire := req.URL.Query().Get("expire") // obrigatório agora

	if originalUrl == "" {
		helpers.JsonError(rw, http.StatusBadRequest, "A URL não pode ser vazia")
		return
	}

	if alias == "" || expire == "" {
		helpers.JsonError(rw, http.StatusBadRequest, "Os parâmetros 'alias' e 'expire' são obrigatórios")
		return
	}

	// valida URL
	if _, err := url.ParseRequestURI(originalUrl); err != nil {
		helpers.JsonError(rw, http.StatusBadRequest, "URL inválida")
		return
	}

	// expiração
	var expiresAt time.Time
	if d, err := helpers.ParseExpireParam(expire); err != nil {
		helpers.JsonError(rw, http.StatusBadRequest, err.Error())
		return
	} else if d > 0 {
		expiresAt = time.Now().Add(d)
	}

	// criptografa URL
	encryptedUrl, err := utilPack.Encrypt(originalUrl)
	if err != nil {
		helpers.JsonError(rw, http.StatusInternalServerError, "Erro ao criptografar a URL")
		return
	}

	// valida e usa alias
	if !regexp.MustCompile(`^[a-zA-Z0-9-_]+$`).MatchString(alias) {
		helpers.JsonError(rw, http.StatusBadRequest, "Alias inválido. Use apenas letras, números, hífens ou underscores.")
		return
	}

	if alias == "gotoShorten" || alias == "qrcode" {
		helpers.JsonError(rw, http.StatusBadRequest, "Alias reservado. Escolha outro.")
		return
	}

	schemas.Store.Lock()
	if _, exists := schemas.Store.M[alias]; exists {
		schemas.Store.Unlock()
		helpers.JsonError(rw, http.StatusConflict, "Alias já em uso")
		return
	}

	creator := helpers.ClientIP(req)
	schemas.Store.M[alias] = schemas.UrlEntry{
		Encrypted: encryptedUrl,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
		CreatorIP: creator,
	}
	schemas.Store.Unlock()

	// monta short URL
	host := req.Host
	if host == "" {
		host = "localhost:8080"
	}
	shortUrl := fmt.Sprintf("http://%s/%s", host, alias)

	// QR Code
	png, err := qrcode.Encode(shortUrl, qrcode.Medium, 256)
	if err != nil {
		helpers.JsonError(rw, http.StatusInternalServerError, "Erro ao gerar QR Code")
		return
	}
	qrB64 := base64.StdEncoding.EncodeToString(png)
	qrUrl := fmt.Sprintf("http://%s/qrcode?alias=%s", host, alias)

	// resposta JSON
	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(rw).Encode(map[string]any{
		"original_url": originalUrl,
		"short_url":    shortUrl,
		"qrcode_url":   qrUrl,
		"alias":        alias,
		"expire":       expire,
		"expires_at_iso": func() string {
			if !expiresAt.IsZero() {
				return expiresAt.UTC().Format(time.RFC3339)
			}
			return ""
		}(),
		"created_by_ip":  creator,
		"qr_code_base64": qrB64,
	})
}
