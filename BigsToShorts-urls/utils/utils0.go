package utils

import (
	pub_vars "ShortedUrls/tools"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// ------------------- CRIPTOGRAFIA -------------------

func valideSize(sz int) bool { return (sz != 16 && sz != 24 && sz != 32) }

func Encrypt(originalUrl string) (string, error) {

	if valideSize(len(pub_vars.SecretKey)) {
		return "", fmt.Errorf("SecretKey precisa ter 16, 24 ou 32 bytes")
	}

	block, err := aes.NewCipher([]byte(pub_vars.SecretKey))
	if err != nil {
		return "", err
	}

	plaintext := []byte(originalUrl)
	ciphertext := make([]byte, aes.BlockSize+len(plaintext))

	iv := ciphertext[:aes.BlockSize]
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}

	stream := cipher.NewCTR(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintext)

	return hex.EncodeToString(ciphertext), nil
}

func Decrypt(encryptedUrl string) (string, error) {

	if valideSize(len(pub_vars.SecretKey)) {
		return "", fmt.Errorf("SecretKey precisa ter 16, 24 ou 32 bytes")
	}

	block, err := aes.NewCipher([]byte(pub_vars.SecretKey))
	if err != nil {
		return "", err
	}

	ciphertext, err := hex.DecodeString(encryptedUrl)
	if err != nil {
		return "", err
	}

	if len(ciphertext) < aes.BlockSize {
		return "", fmt.Errorf("ciphertext curto")
	}

	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	stream := cipher.NewCTR(block, iv)
	stream.XORKeyStream(ciphertext, ciphertext)

	return string(ciphertext), nil
}
