package main

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gtvkeys/gtvkeys"
)

type remote struct{ ip, dir string }

func (r remote) run(action string) error {
	args := []string{"-ip", r.ip, "-cert", filepath.Join(r.dir, "cert.pem"), "-key", filepath.Join(r.dir, "key.pem")}
	switch action {
	case "pair":
		return gtvkeys.Run(append(args, "-pair"))
	case "on", "off", "toggle":
	default:
		return errors.New("unknown command")
	}

	if err := r.reachable(); err != nil {
		if !os.IsTimeout(err) || action == "off" || os.Getenv("TV_MAC") == "" {
			return err
		}
		log.Print("remote timed out, trying Wake-on-LAN")
		if err := r.wake(); err != nil {
			return err
		}
	}
	args = append(args, "-settlems", "700", "-postms", "2500")
	switch action {
	case "on":
		// Without -force gtvkeys suppresses all keys while the TV is asleep.
		args = append(args, "-keys", "KEYCODE_WAKEUP", "-force")
	case "off":
		args = append(args, "-action", "power")
	case "toggle":
		args = append(args, "-action", "power", "-force")
	}
	return gtvkeys.Run(args)
}

func handler(token string, send func(string) error) http.Handler {
	var busy sync.Mutex
	mux := http.NewServeMux()
	for _, action := range []string{"on", "off", "toggle"} {
		mux.HandleFunc("POST /tv/"+action, func(w http.ResponseWriter, r *http.Request) {
			if token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			if !busy.TryLock() {
				http.Error(w, "TV busy", http.StatusConflict)
				return
			}
			defer busy.Unlock()
			if err := send(action); err != nil {
				log.Printf("TV %s: %v", action, err)
				http.Error(w, "TV command failed", http.StatusBadGateway)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
	return mux
}

func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: %s pair|on|off|toggle|serve TV_IPV4", os.Args[0])
	}
	ip, err := netip.ParseAddr(os.Args[2])
	if err != nil || !ip.Is4() {
		return errors.New("expected TV IPv4 address")
	}
	dir := os.Getenv("CREDENTIALS_DIRECTORY")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(base, "tv-toggle")
	}
	tv := remote{ip.String(), dir}
	switch os.Args[1] {
	case "pair":
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		return tv.run("pair")
	case "serve":
		token := os.Getenv("TV_TOKEN")
		if len(token) < 32 {
			return errors.New("TV_TOKEN must be at least 32 characters")
		}
		server := http.Server{Addr: "127.0.0.1:8082", Handler: handler(token, tv.run), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
		return server.ListenAndServe()
	default:
		return tv.run(os.Args[1])
	}
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
