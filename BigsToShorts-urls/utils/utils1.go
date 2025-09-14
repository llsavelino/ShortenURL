package utils

import (
	pub_vars "ShortedUrls/tools"
	"crypto/rand"
	"log"
	"math/big"
	"time"
)

// ------------------- ID CURTO -------------------

func GenerateShortUrlID() string {

	b := make([]byte, 6)
	for i := range b {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(pub_vars.LetterRunes))))
		if err != nil {
			log.Fatal(err)
		}

		b[i] = byte(pub_vars.LetterRunes[num.Int64()])
	}

	return func(s []byte) string {
		time.Sleep(1 * time.Microsecond)
		return string(s)
	}(b)
}
