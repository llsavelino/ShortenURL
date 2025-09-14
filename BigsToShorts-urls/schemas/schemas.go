package schemas

import (
	"sync"
	"time"
)

// ------------------- MODELO & STORE -------------------

type UrlEntry struct {
	Encrypted string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatorIP string    `json:"creator_ip"`
}

type StoreType struct {
	sync.Mutex
	M map[string]UrlEntry
}

var Store = StoreType{M: make(map[string]UrlEntry)}

/*
var (
	Store = struct {
		sync.Mutex
		M map[string]UrlEntry
	}{M: make(map[string]UrlEntry)}
)
*/
