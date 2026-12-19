package funcs

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/go-rod/rod/lib/launcher"
)

// userDataDir returns the Chrome profile directory used by the bot.
//
// Go does not expand "~", so the previous literal "~/.config/google-chrome"
// created a directory named "~" in the working directory. A dedicated profile
// (instead of the user's real Chrome profile) also avoids clashing with an
// already running Chrome. Override with FB_USER_DATA_DIR.
func userDataDir() string {
	if d := os.Getenv("FB_USER_DATA_DIR"); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "fb-marketplace-poster-profile"
	}
	return filepath.Join(home, ".config", "fb-marketplace-poster")
}

// headless is true unless FB_HEADLESS is "false"/"0". Run with FB_HEADLESS=false
// the first time so you can log in or solve a captcha / 2FA by hand.
func headless() bool {
	switch strings.ToLower(os.Getenv("FB_HEADLESS")) {
	case "false", "0", "no":
		return false
	}
	return true
}

func newLauncher() *launcher.Launcher {
	return launcher.New().
		UserDataDir(userDataDir()).
		Leakless(true).
		NoSandbox(true).
		Headless(headless())
}
