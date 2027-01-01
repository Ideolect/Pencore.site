package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestTheDoorOnlyReads(t *testing.T) {
	var asked atomic.Int32
	inside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.Method != http.MethodGet || r.Header.Get("Cookie") != "" || r.Header.Get("X-Visitor") != "" {
			t.Errorf("%s passed on with %v", r.Method, r.Header)
		}
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			if r.Header.Get("Authorization") != "Bearer viewer-secret" {
				t.Errorf("key = %q", r.Header.Get("Authorization"))
			}
			w.Header().Set("Set-Cookie", "inner=1")
			_, _ = w.Write([]byte(`{}`))
			return
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("a page got the key")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<body><main id="m"><h1>x</h1></main>`))
	}))
	defer inside.Close()
	d := newDoor(inside.URL, "viewer-secret")
	do := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer visitor")
		r.Header.Set("Cookie", "a=b")
		r.Header.Set("X-Visitor", "1")
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		if strings.Contains(w.Body.String(), "viewer-secret") || strings.Contains(strings.Join(w.Header().Values("Set-Cookie"), ""), "inner") {
			t.Errorf("%s %s leaks: %v %s", method, path, w.Header(), w.Body)
		}
		return w
	}
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT"} {
		if w := do(m, "/v1/console/findings"); w.Code != http.StatusForbidden {
			t.Errorf("%s = %d", m, w.Code)
		}
	}
	for _, p := range []string{"/v1/keys", "/v1/admin/tenants", "/v1/members", "/v1/auth/github", "/v1/export/x", "/v1//keys", "/v1/x/../keys", "/v1/%6beys"} {
		if w := do("GET", p); w.Code != http.StatusForbidden {
			t.Errorf("%s = %d", p, w.Code)
		}
	}
	for p, want := range map[string]string{"/": "text/html", "/site/site.css": "text/css", "/site/site.js": "javascript", "/site/icon.svg": "image/svg", "/site/motion.js": "javascript", "/site/gsap.min.js": "javascript", "/site/scrolltrigger.min.js": "javascript", "/site/sora.woff2": "font/woff2", "/site/jetbrains-mono.woff2": "font/woff2", "/site/share.png": "image/png", "/site/ways-wide.webp": "image/webp"} {
		w := do("GET", p)
		if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), want) || w.Body.Len() == 0 || w.Header().Get("Content-Security-Policy") != policy {
			t.Errorf("%s = %d %v", p, w.Code, w.Header())
		}
	}
	for _, p := range []string{"/site/", "/site/none.js", "/site/index.html/"} {
		if w := do("GET", p); w.Code == http.StatusOK {
			t.Errorf("%s = %d", p, w.Code)
		}
	}
	if asked.Load() != 0 {
		t.Fatalf("%d refused requests reached Pencore", asked.Load())
	}
	if w := do("GET", "/overview"); !strings.Contains(w.Body.String(), `<main id="m">`+banner) || !strings.Contains(w.Header().Get("Set-Cookie"), "__Host-sn_csrf=demo") {
		t.Errorf("page = %s %v", w.Body, w.Header())
	}
	do("GET", "/v1/overview")
	do("GET", "/v1/overview")
	if asked.Load() != 2 {
		t.Errorf("asked %d times; a kept answer is reused", asked.Load())
	}
}
