package config

import "testing"

func TestBrowserConfiguration(t *testing.T) {
	t.Setenv("SOUNDCLOUD_MODE", "browser")
	t.Setenv("SOUNDCLOUD_ACCESS_TOKEN", "")
	t.Setenv("SOUNDCLOUD_CLIENT_ID", "")
	t.Setenv("SOUNDCLOUD_CLIENT_SECRET", "")
	t.Setenv("SOUNDCLOUD_BROWSER_TIMEOUT", "30s")
	t.Setenv("SOUNDCLOUD_BROWSER_PATH", "/usr/bin/chromium-browser")
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SoundCloud.Mode != SourceBrowser || cfg.SoundCloud.BrowserPath != "/usr/bin/chromium-browser" {
		t.Fatalf("incorrect browser configuration: %+v", cfg.SoundCloud)
	}
	t.Setenv("SOUNDCLOUD_BROWSER_TIMEOUT", "0s")
	if _, err = New(); err == nil {
		t.Fatal("zero browser timeout accepted")
	}
	t.Setenv("SOUNDCLOUD_BROWSER_TIMEOUT", "30s")
	t.Setenv("SOUNDCLOUD_MODE", "unknown")
	if _, err = New(); err == nil {
		t.Fatal("invalid source mode accepted")
	}
}
