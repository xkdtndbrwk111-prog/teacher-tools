// Isolated local-only synthetic P2 discovery responders. No game engine.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
)

type endpoint struct {
	IP   string `json:"ip"`
	Port int    `json:"port"`
}
type identity struct {
	ID       string   `json:"id"`
	Boot     string   `json:"boot"`
	Build    string   `json:"build"`
	Network  string   `json:"network"`
	Endpoint endpoint `json:"endpoint"`
}
type challenge struct {
	identity
	Nonce     string `json:"nonce"`
	ExpiresAt int64  `json:"expiresAt"`
}

func main() {
	n := flag.Int("n", 10, "synthetic servers")
	base := flag.Int("base", 28900, "first port")
	keyFile := flag.String("key-file", "", "private base64 key file")
	flag.Parse()
	if *n < 1 || *n > 10 || *base < 1024 || *base+*n > 65535 {
		log.Fatal("invalid config")
	}
	b, e := os.ReadFile(*keyFile)
	if e != nil {
		log.Fatal("key unavailable")
	}
	key, e := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if e != nil || len(key) != 32 {
		log.Fatal("invalid key")
	}
	for i := 1; i <= *n; i++ {
		port := *base + i - 1
		id := identity{ID: fmt.Sprintf("sim-%d", i), Boot: "simboot", Build: "test", Network: "synthetic", Endpoint: endpoint{IP: "127.0.0.1", Port: port}}
		mux := http.NewServeMux()
		mux.HandleFunc("/pool/v1/hello", func(w http.ResponseWriter, r *http.Request) { _ = json.NewEncoder(w).Encode(id) })
		mux.HandleFunc("/pool/v1/prove", func(w http.ResponseWriter, r *http.Request) {
			var c challenge
			if json.NewDecoder(r.Body).Decode(&c) != nil || c.identity != id {
				http.Error(w, "invalid", 400)
				return
			}
			raw, _ := json.Marshal([]any{"hoja-pool-discovery-v1", c.ID, c.Nonce, c.ExpiresAt, c.Endpoint.IP, c.Endpoint.Port, c.Boot, c.Build, c.Network})
			mac := hmac.New(sha256.New, key)
			mac.Write(raw)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": c.ID, "proof": hex.EncodeToString(mac.Sum(nil))})
		})
		ln, e := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if e != nil {
			log.Fatal(e)
		}
		go http.Serve(ln, mux)
	}
	fmt.Println("SIM_READY", *n)
	select {}
}
