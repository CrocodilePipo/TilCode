package skills

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInstallFromURLZipSlip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("../../bad")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("bad"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()
	if _, err := InstallFromURL(t.Context(), srv.URL, NewCatalog(), t.TempDir()); err == nil {
		t.Fatal("expected unsafe path error")
	}
}

func TestInstallFromURLHappy(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("myskill/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("---\nname: myskill\ndescription: mine\n---\nbody\n"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()
	catalog := NewCatalog()
	name, err := InstallFromURL(t.Context(), srv.URL, catalog, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if name != "myskill" {
		t.Fatalf("name = %q", name)
	}
	if _, ok := catalog.Get("myskill"); !ok {
		t.Fatal("installed skill not loaded")
	}
}

func TestInstallFromHTMLInstallCommandRepoZip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var repoZip bytes.Buffer
	zw := zip.NewWriter(&repoZip)
	w, err := zw.Create("skills-main/skills/frontend-design/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("---\nname: frontend-design\ndescription: frontend\n---\nbody\n"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			_, _ = w.Write([]byte(`<code>npx skills add ` + "http://" + r.Host + `/repo.zip --skill frontend-design</code>`))
		case "/repo.zip":
			_, _ = w.Write(repoZip.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	catalog := NewCatalog()
	name, err := InstallFromURL(t.Context(), srv.URL+"/page", catalog, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if name != "frontend-design" {
		t.Fatalf("name = %q", name)
	}
	if _, ok := catalog.Get("frontend-design"); !ok {
		t.Fatal("frontend-design not loaded")
	}
}

func TestInstallRepoZipWithRequestedSkill(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var repoZip bytes.Buffer
	zw := zip.NewWriter(&repoZip)
	w, err := zw.Create("skills-main/skills/frontend-design/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("---\nname: frontend-design\ndescription: frontend\n---\nbody\n"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(repoZip.Bytes())
	}))
	defer srv.Close()
	catalog := NewCatalog()
	name, err := InstallFromURLWithSkill(t.Context(), srv.URL+"/main.zip", "frontend-design", catalog, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if name != "frontend-design" {
		t.Fatalf("name = %q", name)
	}
	if _, ok := catalog.Get("frontend-design"); !ok {
		t.Fatal("frontend-design not loaded")
	}
	if _, ok := catalog.Get("skills-main"); ok {
		t.Fatal("repo top-level directory should not be installed as a skill")
	}
}

func TestInstallRepoZipAutoDiscoversSkillSubdirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var repoZip bytes.Buffer
	zw := zip.NewWriter(&repoZip)
	w, err := zw.Create("skills-main/skills/frontend-design/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("---\nname: frontend-design\ndescription: frontend\n---\nbody\n"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(repoZip.Bytes())
	}))
	defer srv.Close()
	catalog := NewCatalog()
	name, err := InstallFromURL(t.Context(), srv.URL+"/main.zip", catalog, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if name != "frontend-design" {
		t.Fatalf("name = %q", name)
	}
	if _, ok := catalog.Get("frontend-design"); !ok {
		t.Fatal("frontend-design not loaded")
	}
}

func TestParseInstallCommand(t *testing.T) {
	repo, skill := parseInstallCommand(`npx skills add https://github.com/anthropics/skills --skill frontend-design`)
	if repo != "https://github.com/anthropics/skills" || skill != "frontend-design" {
		t.Fatalf("repo=%q skill=%q", repo, skill)
	}
}

func TestDeriveSkillsShSource(t *testing.T) {
	repo, skill := deriveSkillsShSource("https://www.skills.sh/anthropics/skills/frontend-design")
	if repo != "https://github.com/anthropics/skills" || skill != "frontend-design" {
		t.Fatalf("repo=%q skill=%q", repo, skill)
	}
}
