//go:build linux && !android

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitengine/purego"
)

func TestCursorStartup(t *testing.T) {
	const arg = "my music/song.flac"
	if os.Getenv("LILT_TEST_CURSOR_CHILD") == "1" {
		prepareCursor()
		if os.Args[len(os.Args)-1] != arg {
			t.Fatal("lost launch argument")
		}
		lib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			t.Fatal(err)
		}
		defer purego.Dlclose(lib)
		var getenv func(string) string
		purego.RegisterLibFunc(&getenv, lib, "g_getenv")
		for _, key := range []string{"USE_POINTER_VIEWPORT", "DCONF_PROFILE"} {
			if got, want := getenv(key), os.Getenv("WANT_"+key); got != want {
				t.Errorf("GLib %s = %q, want %q", key, got, want)
			}
		}
		return
	}

	if lib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL); err != nil {
		t.Skipf("GLib unavailable: %v", err)
	} else {
		purego.Dlclose(lib)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	config := filepath.Join(home, ".config")
	dir := filepath.Join(config, "dconf")
	profile := filepath.Join(dir, "lilt-cursor.profile")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	check := func(name, viewport, dconf string, extra ...string) {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestCursorStartup$", "--", arg)
			cmd.Env = append([]string{
				"LILT_TEST_CURSOR_CHILD=1", "HOME=" + home,
				"XDG_CURRENT_DESKTOP=Plasma:KDE", "WAYLAND_DISPLAY=wayland-0",
				"WANT_USE_POINTER_VIEWPORT=" + viewport, "WANT_DCONF_PROFILE=" + dconf,
			}, extra...)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
	check("default off", "", "")
	if err := os.WriteFile(profile, []byte("service-db:keyfile/lilt_cursor\nuser-db:user\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check("missing keyfile", "", "")
	if err := os.WriteFile(filepath.Join(dir, "lilt_cursor.txt"), []byte("[org/gnome/desktop/interface]\ncursor-size=36\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check("enabled", "1", profile)
	check("custom config", "1", profile, "HOME="+t.TempDir(), "XDG_CONFIG_HOME="+config)
	check("other desktop", "", "", "XDG_CURRENT_DESKTOP=GNOME")
	check("no wayland", "", "", "WAYLAND_DISPLAY=")
	check("forced X11", "", "", "GDK_BACKEND=x11")
	check("explicit off", "0", "", "USE_POINTER_VIEWPORT=0")
	check("explicit profile", "", "other", "DCONF_PROFILE=other")
	check("matching profile", "1", profile, "DCONF_PROFILE="+profile)
	check("matching viewport", "1", profile, "USE_POINTER_VIEWPORT=1")
	check("manual launcher", "1", profile, "USE_POINTER_VIEWPORT=1", "DCONF_PROFILE="+profile)
}
