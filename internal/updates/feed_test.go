package updates

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestSignedFeedDownload(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const payload = "test binary"
	feed := fmt.Sprintf(`{"version":"2.0.0","assets":{"linux-amd64":{"url":"package","kind":"binary","size":%d,"sha256":"%x"}}}`, len(payload), sha256.Sum256([]byte(payload)))
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, []byte(feed)))
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/feed":
			fmt.Fprint(w, feed)
		case "/feed.sig":
			fmt.Fprint(w, sig)
		case "/package":
			fmt.Fprint(w, payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New("1.0.0")
	c.updater.Platform = "linux-amd64"
	c.updater.Executable = t.TempDir() + "/middleman"
	c.updater.FeedURL = srv.URL + "/feed"
	c.updater.PublicKey = base64.StdEncoding.EncodeToString(pub)
	c.updater.Client = srv.Client()
	rel, err := c.Check(t.Context())
	if err != nil || rel == nil || !rel.Installable {
		t.Fatalf("signed feed: %v %v", rel, err)
	}
	dl, err := c.Download(t.Context(), rel, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(dl.Path)
	if !dl.ValidFor(rel) {
		t.Fatal("verified release was not staged")
	}
	if err := os.WriteFile(dl.Path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if dl.ValidFor(rel) {
		t.Fatal("changed release was accepted")
	}
	c.updater.PublicKey = base64.StdEncoding.EncodeToString(make([]byte, ed25519.PublicKeySize))
	if _, err = c.Check(t.Context()); err == nil {
		t.Fatal("untrusted feed was accepted")
	}
}
