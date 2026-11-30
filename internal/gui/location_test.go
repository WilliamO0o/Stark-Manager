package gui

import (
	"testing"

	"github.com/WilliamO0o/Stark-Manager/internal/diagnostic"
)

func TestLibraryLocationUsesMountNameAndRelativeFolders(t *testing.T) {
	mount := &diagnostic.Mount{Target: "/run/media/test/Meu Disco"}
	if got := LibraryLocation("/run/media/test/Meu Disco/Backups/ROMs", mount); got != "Meu Disco › Backups › ROMs" {
		t.Fatalf("location = %q", got)
	}
	mount.Target = `/run/media/test/HD\x201T`
	if got := LibraryLocation(mount.Target+`/ROMs\x20locais`, mount); got != `HD 1T › ROMs\x20locais` {
		t.Fatalf("location should decode only the volume label: %q", got)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if got := LibraryLocation(home, nil); got != "Pasta pessoal" {
		t.Fatalf("home location = %q", got)
	}
}
