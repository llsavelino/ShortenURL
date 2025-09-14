package helpers

import (
	"fmt"
	"time"
)

func ParseExpireParam(v string) (time.Duration, error) {
	switch v {
	case "1h":
		return time.Hour, nil
	case "24h":
		return 24 * time.Hour, nil
	case "7d":
		return 7 * 24 * time.Hour, nil
	case "", "0":
		// sem expiração explícita (pode ajustar política)
		return 0, nil
	default:
		return 0, fmt.Errorf("valor inválido para expire (use 1h, 24h ou 7d)")
	}
}
