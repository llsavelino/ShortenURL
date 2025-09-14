package main

import (
	"C"
	rts "ShortedUrls/handlers"
	helpers "ShortedUrls/helpers"
	"log"
	"net/http"
	"time"
)

func main() {

	patchs := []string{`/gotoShorten`, `/qrcode`, `/`}

	http.HandleFunc(patchs[0], helpers.WithRateLimit(rts.ShortenUrl))
	http.HandleFunc(patchs[1], rts.GenerateQRCode)
	http.HandleFunc(patchs[2], rts.RedirectToOriginalUrl)

	defer log.Println("Servidor iniciado na porta ]8080[ 🚀")
	log.Fatal(http.ListenAndServe(":8080", nil))
	time.Sleep(1 * time.Second)
}
