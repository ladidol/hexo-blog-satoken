package app

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	root := t.TempDir()
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Add("Set-Cookie", "a=1")
		w.Header().Add("Set-Cookie", "b=2")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, r.Method+" "+r.RequestURI+" "+r.Header.Get("Cookie")+" "+string(b))
	})
	for _, name := range []string{"blog", "admin"} {
		dir := filepath.Join(root, name, "dist")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if _, err := previewHandler(root, name, api); err == nil {
			t.Fatal("missing index accepted")
		}
		for file, body := range map[string]string{"index.html": name, "app.js": "app", "../source.js": "private"} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink("../source.js", filepath.Join(dir, "linked.js")); err != nil {
			t.Fatal(err)
		}
		handler, err := previewHandler(root, name, api)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			method, target string
			status         int
			body           string
		}{
			{"GET", "/", 200, name},
			{"GET", "/articles/1", 200, name},
			{"GET", "/apiary", 200, name},
			{"HEAD", "/login", 200, ""},
			{"GET", "/app.js?v=2", 200, "app"},
			{"GET", "/missing.js", 404, "404 page not found\n"},
			{"GET", "/linked.js", 404, "404 page not found\n"},
			{"POST", "/articles/1", 405, ""},
			{"GET", "/api?current=1", 201, "GET /?current=1 sid=abc payload"},
			{"POST", "/api/test%2Ffile?q=a%20b", 201, "POST /test%2Ffile?q=a%20b sid=abc payload"},
		} {
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader("payload"))
			req.Header.Set("Cookie", "sid=abc")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.status || w.Body.String() != tc.body {
				t.Errorf("%s %s %s: got %d %q, want %d %q", name, tc.method, tc.target, w.Code, w.Body, tc.status, tc.body)
			}
			if tc.status == 201 && (len(w.Header().Values("Set-Cookie")) != 2 || req.RequestURI != tc.target) {
				t.Error("API request or response headers changed")
			}
		}
	}
}

func TestPreviewReleasesBackendPortOnConflict(t *testing.T) {
	address := "127.0.0.1:8080"
	occupied, err := net.Listen("tcp", address)
	if err != nil {
		t.Skip("preview port already in use")
	}
	defer occupied.Close()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	backend := probe.Addr().String()
	probe.Close()
	root := t.TempDir()
	for _, name := range []string{"blog", "admin"} {
		dist := filepath.Join(root, name, "dist")
		if err := os.MkdirAll(dist, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	a := App{HTTP: &http.Server{Addr: backend, Handler: http.NotFoundHandler()}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := a.RunWithPreview(ctx, root); err == nil || !strings.Contains(err.Error(), address) {
		t.Fatalf("want preview bind error, got %v", err)
	}
	released, err := net.Listen("tcp", backend)
	if err != nil {
		t.Fatal("backend port was not released:", err)
	}
	released.Close()
}
