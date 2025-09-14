package tools

import (
	"sync"
)

// Chave AES (precisa ter 16, 24 ou 32 caracteres)
var SecretKey = "12345678901234567890123456789012"

var BaseURL = "https://localhost:8080" // Defina sua URL base aqui, ou deixe vazio para detectar dinamicamente
// Conjunto de caracteres para gerar IDs automáticos
var LetterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

// Armazena as URLs em memória (mapa protegido por mutex)
var URLrlStore = make(map[string]string)
var Mut sync.Mutex
