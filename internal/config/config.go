package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/unix1/blug/internal/site"
	"go.yaml.in/yaml/v4"
)

type Config struct {
	SiteHeader      string `yaml:"site_header"`
	SiteTitle       string `yaml:"site_title"`
	SiteSubtitle    string `yaml:"site_subtitle"`
	SiteDescription string `yaml:"site_description"`
	SiteFooter      string `yaml:"site_footer"`
	ListingHeading  string `yaml:"listing_heading"`
	SiteURL         string `yaml:"site_url"`
}

func Load(siteRoot string) (Config, error) {
	path := filepath.Join(siteRoot, site.ConfigFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, fmt.Errorf("%s not found in %s (run blug init)", site.ConfigFile, siteRoot)
		}
		return Config{}, err
	}
	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return Config{}, fmt.Errorf("%s: %w", site.ConfigFile, err)
	}
	siteURL, err := parseSiteURL(cfg.SiteURL)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", site.ConfigFile, err)
	}
	cfg.SiteURL = siteURL
	return cfg, nil
}

func parseSiteURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", nil
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("site_url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("site_url must be an http or https origin, like https://example.com")
	}
	if u.Host == "" || u.Opaque != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("site_url must be an http or https origin, like https://example.com")
	}
	if strings.Trim(u.Path, "/") != "" {
		return "", fmt.Errorf("site_url must be an origin only, like https://example.com")
	}
	return u.Scheme + "://" + u.Host, nil
}
