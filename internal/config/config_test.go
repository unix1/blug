package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	root := t.TempDir()
	raw := `site_header: Header
site_title: Title
site_subtitle: Sub
site_description: Desc
site_footer: Footer
listing_heading: Posts
`
	if err := os.WriteFile(filepath.Join(root, "blug.yaml"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteHeader != "Header" || cfg.SiteTitle != "Title" || cfg.SiteSubtitle != "Sub" {
		t.Fatalf("site fields: %+v", cfg)
	}
	if cfg.SiteDescription != "Desc" || cfg.SiteFooter != "Footer" {
		t.Fatalf("site chrome: %+v", cfg)
	}
	if cfg.ListingHeading != "Posts" {
		t.Fatalf("listing: %+v", cfg)
	}
	if cfg.SiteURL != "" {
		t.Fatalf("site_url: %+v", cfg)
	}
}

func TestLoadSiteURL(t *testing.T) {
	root := t.TempDir()
	raw := `site_url: "https://example.com/"
`
	if err := os.WriteFile(filepath.Join(root, "blug.yaml"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteURL != "https://example.com" {
		t.Fatalf("site_url: %q", cfg.SiteURL)
	}
}

func TestLoadSiteURLInvalid(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "blug.yaml"), []byte("site_url: example.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "site_url") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadSiteURLPath(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "blug.yaml"), []byte("site_url: https://example.com/blog\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "origin") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadMissing(t *testing.T) {
	_, err := Load(t.TempDir())
	if err == nil {
		t.Fatal("expected missing config error")
	}
	if !strings.Contains(err.Error(), "blug.yaml") {
		t.Fatalf("error should mention blug.yaml: %v", err)
	}
}
