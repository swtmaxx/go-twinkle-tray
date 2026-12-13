package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		cur, latest string
		want        int
	}{
		{"1.0.0", "1.0.1", 1},
		{"1.0.0", "v1.0.1", 1},
		{"v1.0.1", "v1.0.1", 0},
		{"1.0.1", "1.0.0", -1},
		{"1.0.9", "1.0.10", 1},
		{"1.2.0", "1.10.0", 1},
		{"1.0.1-beta.1", "1.0.1", 1},
		{"1.0.1", "1.0.1-beta.1", -1},
		{"1.0.0", "2.0", 1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.cur, tc.latest); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.cur, tc.latest, got, tc.want)
		}
	}
}

func TestParseReleasePicksInstallerOverPortable(t *testing.T) {
	raw := []byte(`{
		"tag_name": "v1.0.1",
		"html_url": "https://github.com/swtmaxx/go-twinkle-tray/releases/tag/v1.0.1",
		"body": "notes",
		"assets": [
			{"name": "Go.Twinkle.Tray.exe", "browser_download_url": "https://github.com/swtmaxx/go-twinkle-tray/releases/download/v1.0.1/Go.Twinkle.Tray.exe", "size": 123},
			{"name": "go-twinkle-tray-setup-1.0.1-amd64.exe", "browser_download_url": "https://github.com/swtmaxx/go-twinkle-tray/releases/download/v1.0.1/go-twinkle-tray-setup-1.0.1-amd64.exe", "size": 456}
		]
	}`)
	info, err := ParseRelease(raw)
	if err != nil {
		t.Fatalf("ParseRelease error: %v", err)
	}
	if info.Version != "1.0.1" {
		t.Fatalf("Version = %q, want 1.0.1", info.Version)
	}
	if info.AssetName != "go-twinkle-tray-setup-1.0.1-amd64.exe" {
		t.Fatalf("AssetName = %q, want installer asset", info.AssetName)
	}
	if info.AssetSize != 456 {
		t.Fatalf("AssetSize = %d, want 456", info.AssetSize)
	}
}

func TestCheckLatestFromURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v1.0.2","html_url":"https://github.com/swtmaxx/go-twinkle-tray/releases/tag/v1.0.2","assets":[{"name":"go-twinkle-tray-setup-1.0.2-amd64.exe","browser_download_url":"https://github.com/x/y.exe","size":10}]}`))
	}))
	defer srv.Close()

	info, hasUpdate, err := checkLatestFromURL(context.Background(), srv.Client(), srv.URL, "1.0.1")
	if err != nil {
		t.Fatalf("checkLatestFromURL error: %v", err)
	}
	if !hasUpdate || info.Version != "1.0.2" {
		t.Fatalf("got hasUpdate=%v version=%q", hasUpdate, info.Version)
	}

	_, hasUpdateSame, err := checkLatestFromURL(context.Background(), srv.Client(), srv.URL, "1.0.2")
	if err != nil {
		t.Fatalf("checkLatestFromURL same version error: %v", err)
	}
	if hasUpdateSame {
		t.Fatalf("expected hasUpdate=false for same version")
	}
}

func TestValidateAssetURL(t *testing.T) {
	if err := ValidateAssetURL("https://github.com/swtmaxx/go-twinkle-tray/releases/download/v1.0.1/setup.exe"); err != nil {
		t.Fatalf("unexpected error for github.com: %v", err)
	}
	if err := ValidateAssetURL("https://objects.githubusercontent.com/github-production-release-asset/123"); err != nil {
		t.Fatalf("unexpected error for objects.githubusercontent.com: %v", err)
	}
	if err := ValidateAssetURL("http://github.com/a.exe"); err == nil {
		t.Fatal("expected error for http scheme")
	}
	if err := ValidateAssetURL("https://evil.example.com/a.exe"); err == nil {
		t.Fatal("expected error for untrusted host")
	}
}

func TestDownloadWithClient(t *testing.T) {
	payload := []byte("installer-binary-content")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "setup.exe")
	if err := downloadWithClient(context.Background(), srv.Client(), srv.URL, dest); err != nil {
		t.Fatalf("downloadWithClient error: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("downloaded %q, want %q", got, payload)
	}
}
