// Command demo is pencore.site: the website at /, and the Pencore console behind it, read only, with a made-up company.
//
// It starts a private plane and console on loopback, lets Pencore read the sample company into them, and answers
// the public port itself: pages and GET requests pass with a viewer key that never leaves this process, everything
// else is refused. Nothing is stored; each start reads the sample again.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	plane   = "http://127.0.0.1:18100"
	console = "http://127.0.0.1:18443"
	keep    = 30 * time.Second // how long an answer is reused, so many visitors cost the plane one request
	maxKept = 400
	maxBody = 8 << 20
	banner  = `<p class="notice" id="demo-note">This is a live demo with a made-up company, Sample Bank. You can look at everything and change nothing. <a href="/#book">Book a demo for your own company</a></p>`
	// policy holds for the website's own page; the console's pages bring theirs.
	policy = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; font-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"
)

//go:embed web
var web embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatalf("SOLUTION: read the line below; the demo did not start\n    problem:  %v", err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	bin, sample := env("PENCORE_BIN", "/usr/local/bin/pencore"), env("DEMO_SAMPLE", "/sample")
	dir, err := os.MkdirTemp("", "demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	admin := secret()
	base := append(os.Environ(), "HOME="+dir, "SN_ORCH_ADMIN_TOKEN="+admin, "SN_ORCH_DB="+filepath.Join(dir, "plane.db"),
		"SN_ORCH_KEY="+filepath.Join(dir, "orch"), "SN_CVE_DIR="+filepath.Join(dir, "cve"))
	ended := make(chan error, 2)
	start := func(args ...string) error {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Env, cmd.Stdout, cmd.Stderr = base, os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			return err
		}
		go func() { ended <- fmt.Errorf("pencore %s ended: %v", args[0], cmd.Wait()) }()
		return nil
	}
	if err := start("server", "serve", "--host", "127.0.0.1", "--port", "18100"); err != nil {
		return err
	}
	if err := wait(ctx, plane+"/healthz"); err != nil {
		return err
	}
	owner, err := post(plane+"/v1/admin/tenants", admin, map[string]string{"name": "Sample Bank"}, "key", "admin_key")
	if err != nil {
		return err
	}
	operator, err := post(plane+"/v1/keys", owner, map[string]string{"role": "operator", "label": "sample reader"}, "key")
	if err != nil {
		return err
	}
	viewer, err := post(plane+"/v1/keys", owner, map[string]string{"role": "viewer", "label": "public demo"}, "key")
	if err != nil {
		return err
	}
	read := exec.CommandContext(ctx, bin, "read", sample, "--send")
	read.Env = append(base, "PENCORE_ORCH_URL="+plane, "PENCORE_ORCH_KEY="+operator)
	// Exit 2 only says that bugs were found, which is the point of the sample.
	if out, err := read.CombinedOutput(); err != nil && read.ProcessState.ExitCode() != 2 {
		return fmt.Errorf("reading the sample: %v: %s", err, tail(out))
	}
	if err := start("console", "--addr", "127.0.0.1:18443", "--plane", plane); err != nil {
		return err
	}
	if err := wait(ctx, console+"/overview"); err != nil {
		return err
	}
	srv := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: newDoor(console, viewer), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	go func() { ended <- srv.ListenAndServe() }()
	log.Printf("the demo is open on %s", srv.Addr)
	select {
	case err := <-ended:
		return err
	case <-ctx.Done():
		end, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(end)
	}
}

type answer struct {
	at     time.Time
	status int
	head   http.Header
	body   []byte
}

// door is the public side: it only reads.
type door struct {
	to, key string
	client  *http.Client
	room    chan struct{} // how many requests reach Pencore at once
	open    chan struct{} // how many pages keep their event line open
	mu      sync.Mutex
	kept    map[string]answer
}

func newDoor(to, key string) *door {
	return &door{to: to, key: key, room: make(chan struct{}, 16), open: make(chan struct{}, 200), kept: map[string]answer{},
		client: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// closed routes hold sign-in, keys and the administrator's side; a demo has none of them to show.
var closed = []string{"/v1/admin", "/v1/keys", "/v1/auth/", "/v1/members", "/v1/export", "/readyz"}

func (d *door) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		refuse(w, http.StatusForbidden, "this is a read-only demo; nothing can be changed here")
		return
	}
	switch r.URL.Path {
	case "/healthz":
		_, _ = io.WriteString(w, "ok\n")
		return
	case "/":
		website(w, r, "index.html")
		return
	case "/v1/auth/methods":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = io.WriteString(w, `{"github":false,"google":false,"sso":false}`)
		return
	case "/v1/events":
		d.quiet(w, r)
		return
	}
	if path.Clean(r.URL.Path) != r.URL.Path || r.URL.RawPath != "" {
		refuse(w, http.StatusForbidden, "write the address in its plain form")
		return
	}
	if name, ok := strings.CutPrefix(r.URL.Path, "/site/"); ok {
		website(w, r, name)
		return
	}
	for _, c := range closed {
		if strings.HasPrefix(r.URL.Path, c) {
			refuse(w, http.StatusForbidden, "this part is closed in the demo")
			return
		}
	}
	a, err := d.get(r)
	if err != nil {
		log.Printf("%s: %v", r.URL.Path, err)
		refuse(w, http.StatusServiceUnavailable, "the demo is busy; load the page again in a moment")
		return
	}
	for _, h := range []string{"Content-Type", "Content-Security-Policy", "X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy",
		"Permissions-Policy", "Cross-Origin-Opener-Policy", "Cross-Origin-Resource-Policy", "Cache-Control", "Location", "ETag"} {
		if v := a.head.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.Header().Set("Strict-Transport-Security", "max-age=31536000")
	if strings.HasPrefix(a.head.Get("Content-Type"), "text/html") {
		// The pages ask for data only when this half of a sign-in exists. It holds no secret and opens nothing.
		http.SetCookie(w, &http.Cookie{Name: "__Host-sn_csrf", Value: "demo", Path: "/", Secure: true, SameSite: http.SameSiteLaxMode})
	}
	w.WriteHeader(a.status)
	if r.Method == http.MethodGet {
		_, _ = w.Write(a.body)
	}
}

// website answers with a file of the public website, which is built into this program.
func website(w http.ResponseWriter, r *http.Request, name string) {
	body, err := web.ReadFile("web/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Security-Policy", policy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Strict-Transport-Security", "max-age=31536000")
	h.Set("Cache-Control", "public, max-age=300")
	if path.Ext(name) == ".woff2" {
		h.Set("Content-Type", "font/woff2")
		h.Set("Cache-Control", "public, max-age=604800")
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}

// quiet keeps a page's event line open and sends nothing on it but a sign of life: the sample does not change.
// It ends before the four minutes after which Azure closes a request, and the page opens the next one.
func (d *door) quiet(w http.ResponseWriter, r *http.Request) {
	select {
	case d.open <- struct{}{}:
		defer func() { <-d.open }()
	default:
		refuse(w, http.StatusServiceUnavailable, "many people look at the demo now; the pages work without live events")
		return
	}
	line := http.NewResponseController(w)
	_ = line.SetWriteDeadline(time.Now().Add(4 * time.Minute))
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	end, beat := time.NewTimer(220*time.Second), time.NewTicker(20*time.Second)
	defer end.Stop()
	defer beat.Stop()
	for {
		if _, err := io.WriteString(w, ": still here\n\n"); err != nil || line.Flush() != nil {
			return
		}
		select {
		case <-beat.C:
		case <-end.C:
			return
		case <-r.Context().Done():
			return
		}
	}
}

// get answers from what is kept or asks Pencore. The visitor's own headers and cookies are never passed on.
func (d *door) get(r *http.Request) (answer, error) {
	id := r.URL.EscapedPath() + "?" + r.URL.RawQuery
	if len(id) > 2048 {
		return answer{}, fmt.Errorf("address too long")
	}
	d.mu.Lock()
	a, ok := d.kept[id]
	d.mu.Unlock()
	if ok && time.Since(a.at) < keep {
		return a, nil
	}
	select {
	case d.room <- struct{}{}:
		defer func() { <-d.room }()
	case <-time.After(5 * time.Second):
		return answer{}, fmt.Errorf("no room")
	case <-r.Context().Done():
		return answer{}, r.Context().Err()
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, d.to+id, nil)
	if err != nil {
		return answer{}, err
	}
	if strings.HasPrefix(r.URL.Path, "/v1/") {
		req.Header.Set("Authorization", "Bearer "+d.key)
	}
	res, err := d.client.Do(req)
	if err != nil {
		return answer{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return answer{}, err
	}
	if res.StatusCode == http.StatusTooManyRequests {
		if ok {
			return a, nil
		}
		return answer{}, fmt.Errorf("the plane is at its limit")
	}
	if strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		if i := bytes.Index(body, []byte("<main")); i >= 0 {
			if j := bytes.IndexByte(body[i:], '>'); j >= 0 {
				at := i + j + 1
				body = append(append(append([]byte{}, body[:at]...), banner...), body[at:]...)
			}
		}
	}
	a = answer{at: time.Now(), status: res.StatusCode, head: res.Header.Clone(), body: body}
	if res.StatusCode < 500 {
		d.mu.Lock()
		if len(d.kept) >= maxKept {
			clear(d.kept)
		}
		d.kept[id] = a
		d.mu.Unlock()
	}
	return a, nil
}

func refuse(w http.ResponseWriter, status int, why string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "SOLUTION: " + why})
}

// post sends JSON and returns the first of the named fields that the answer holds.
func post(url, token string, body any, fields ...string) (string, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var got map[string]any
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&got); err != nil {
		return "", fmt.Errorf("%s: status %d: %w", url, res.StatusCode, err)
	}
	for _, f := range fields {
		if s, _ := got[f].(string); s != "" {
			return s, nil
		}
	}
	return "", fmt.Errorf("%s: status %d without a key", url, res.StatusCode)
}

func wait(ctx context.Context, url string) error {
	client := &http.Client{Timeout: time.Second}
	for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if res, err := client.Get(url); err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
	}
	return fmt.Errorf("%s did not answer in a minute", url)
}

func secret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func env(name, otherwise string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return otherwise
}

func tail(b []byte) string {
	if len(b) > 800 {
		b = b[len(b)-800:]
	}
	return string(b)
}
