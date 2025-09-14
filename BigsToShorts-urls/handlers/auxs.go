package handlers

import (
	schemas "ShortedUrls/schemas"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

func simcond(u string) bool { return (u == "" || u == "gotoShorten" || u == "qrcode") }

func commit(s *schemas.StoreType, k string) (schemas.UrlEntry, error) {

	s.Lock()
	defer s.Unlock()

	e, ok := s.M[k]
	if !ok {
		return schemas.UrlEntry{}, errors.New("short URL não encontrada")
	}

	return e, nil
}

type ShortenerResponder interface {
	WriteShortenResponse(

		rw http.ResponseWriter,
		originalUrl, shortUrl, qrUrl, alias, expire, creator, qrB64 string,
		expiresAt time.Time,

	)
}

// Response estrutura para facilitar
type ShortenResponse struct {
	OriginalURL  string `json:"original_url"`
	ShortURL     string `json:"short_url"`
	QRCodeURL    string `json:"qrcode_url"`
	Alias        string `json:"alias"`
	Expire       string `json:"expire"`
	ExpiresAtISO string `json:"expires_at_iso"`
	CreatedByIP  string `json:"created_by_ip"`
	QRCodeBase64 string `json:"qr_code_base64"`
}

// Função que retorna JSON
func (s *ShortenResponse) WriteShortenResponse(
	rw http.ResponseWriter,
	originalUrl, shortUrl, qrUrl, alias, expire, creator, qrB64 string,
	expiresAt time.Time,
) {
	resp := ShortenResponse{
		OriginalURL: originalUrl,
		ShortURL:    shortUrl,
		QRCodeURL:   qrUrl,
		Alias:       alias,
		Expire:      expire,
		ExpiresAtISO: func() string {
			if !expiresAt.IsZero() {
				return expiresAt.UTC().Format(time.RFC3339)
			}
			return ""
		}(),
		CreatedByIP:  creator,
		QRCodeBase64: qrB64,
	}

	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(rw).Encode(resp)
}
