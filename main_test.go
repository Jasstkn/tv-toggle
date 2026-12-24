package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func request(h http.Handler, method, path, token string) int {
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func TestCommands(t *testing.T) {
	for _, tc := range []struct {
		method, path, token string
		status              int
		want                string
	}{
		{"POST", "/tv/on", "secret", 204, "on"},
		{"POST", "/tv/off", "secret", 204, "off"},
		{"POST", "/tv/toggle", "secret", 204, "toggle"},
		{"POST", "/tv/on", "wrong", 401, ""},
		{"GET", "/tv/off", "secret", 405, ""},
		{"POST", "/tv/pair", "secret", 404, ""},
	} {
		var sent []string
		h := handler("secret", func(s string) error { sent = append(sent, s); return nil })
		status := request(h, tc.method, tc.path, tc.token)
		if status != tc.status || (tc.want == "" && len(sent) != 0) || (tc.want != "" && (len(sent) != 1 || sent[0] != tc.want)) {
			t.Errorf("%+v got %d %v", tc, status, sent)
		}
	}
}

func TestBusyAndRecovery(t *testing.T) {
	var h http.Handler
	calls := 0
	h = handler("secret", func(string) error {
		calls++
		if calls == 1 {
			if code := request(h, "POST", "/tv/on", "secret"); code != 409 {
				t.Errorf("overlap: %d", code)
			}
			return errors.New("offline")
		}
		return nil
	})
	for _, want := range []int{502, 204} {
		if got := request(h, "POST", "/tv/off", "secret"); got != want {
			t.Errorf("got %d want %d", got, want)
		}
	}
}

func TestMagicPacket(t *testing.T) {
	p, err := magicPacket("00:11:22:33:44:55")
	if err != nil || len(p) != 102 {
		t.Fatal(err, len(p))
	}
	for i, b := range p {
		want := byte(255)
		if i >= 6 {
			want = byte((i-6)%6) * 17
		}
		if b != want {
			t.Fatalf("byte %d = %d", i, b)
		}
	}
	if _, err := magicPacket(""); err == nil {
		t.Fatal("missing address accepted")
	}
}
