//go:build linux && !android

package main

import (
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

func prepareCursor() {
	env := cursorEnv()
	if len(env) == 0 {
		return
	}
	// Without cgo, os.Setenv alone doesn't update libc's environment. Re-exec
	// once before GTK starts so both GTK and dconf see the same settings.
	if err := syscall.Exec("/proc/self/exe", os.Args, append(os.Environ(), env...)); err != nil {
		log.Printf("Lilt: starting without KDE cursor compensation: %v", err)
	}
}

func cursorEnv() []string {
	desktop := strings.Split(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), ":")
	if !slices.Contains(desktop, "KDE") || os.Getenv("WAYLAND_DISPLAY") == "" ||
		os.Getenv("XDG_SESSION_TYPE") == "x11" || os.Getenv("GDK_BACKEND") == "x11" {
		return nil
	}

	config, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	profile := filepath.Join(config, "dconf", "lilt-cursor.profile")
	viewport, hasViewport := os.LookupEnv("USE_POINTER_VIEWPORT")
	dconf, hasProfile := os.LookupEnv("DCONF_PROFILE")
	// Respect explicit overrides, including empty values. The two settings
	// work as a pair; never add just the viewport to an unrelated profile.
	if (hasViewport && viewport != "1") || (hasProfile && dconf != profile) || (hasViewport && hasProfile) {
		return nil
	}
	for _, path := range []string{profile, filepath.Join(config, "dconf", "lilt_cursor.txt")} {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return nil
		}
	}
	var env []string
	if !hasViewport {
		env = append(env, "USE_POINTER_VIEWPORT=1")
	}
	if !hasProfile {
		env = append(env, "DCONF_PROFILE="+profile)
	}
	return env
}
