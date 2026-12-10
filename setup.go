package main

// First run: with no password yet, the panel asks for one (and, if you like, the bot and the Claude token).
// To be sure it is you, it wants the setup code that `notturno install` prints (also in ~/.notturno/setup-code
// and in the log), so nobody else on the network can claim the panel first.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *App) setupCodePath() string { return filepath.Join(a.Cfg.Data, "setup-code") }

// needsSetup: nobody can log in yet (no password in the environment, no person with a password).
func (a *App) needsSetup() bool {
	if a.Cfg.Password != "" || a.Cfg.Open {
		return false
	}
	ready := false
	a.S.View(func(d *data) {
		for _, u := range d.Users {
			ready = ready || u.PassHash != ""
		}
	})
	return !ready
}

// setupAdmin: who the first run is for (the admin `sudo notturno install` added, or this account).
func (a *App) setupAdmin() string {
	name := ""
	a.S.View(func(d *data) {
		for _, u := range d.Users {
			if u.Admin && name == "" {
				name = u.Name
			}
		}
	})
	if name == "" {
		name = currentUser()
	}
	return name
}

// SetupCode: the one-time code for the first run (created when needed).
func (a *App) SetupCode() string {
	if b, err := os.ReadFile(a.setupCodePath()); err == nil && len(strings.TrimSpace(string(b))) >= 6 {
		return strings.TrimSpace(string(b))
	}
	const digits = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = digits[int(b[i])%len(digits)]
	}
	code := string(b[:4]) + "-" + string(b[4:])
	_ = os.MkdirAll(a.Cfg.Data, 0o700)
	_ = os.WriteFile(a.setupCodePath(), []byte(code+"\n"), 0o600)
	return code
}

func hashPassword(pw, salt string) string {
	h := sha256.Sum256([]byte(salt + "\x00" + pw))
	return salt + ":" + hex.EncodeToString(h[:])
}

func (a *App) checkPassword(pw string) bool {
	return a.Cfg.Password != "" && hmac.Equal([]byte(pw), []byte(a.Cfg.Password))
}

// FinishSetup: the code must match; then the first admin gets a password (and what else was given).
func (a *App) FinishSetup(code, password, tgToken, claudeToken, lang string) (string, error) {
	if !a.needsSetup() {
		return "", fmt.Errorf("already set up")
	}
	if !hmac.Equal([]byte(strings.ToUpper(strings.TrimSpace(code))), []byte(a.SetupCode())) {
		return "", fmt.Errorf("wrong setup code: it is printed by `notturno install` (and kept in the data folder, setup-code)")
	}
	if len(password) < 8 {
		return "", fmt.Errorf("the password needs at least 8 characters")
	}
	if err := a.SaveSettings(tgToken, "", lang, false); err != nil {
		return "", err
	}
	name := a.setupAdmin()
	err := a.S.Do(func(d *data) error {
		u := d.User(name)
		if u == nil {
			u = &User{Name: name, Admin: true, Created: time.Now()}
			d.Users = append(d.Users, u)
		}
		u.PassHash = newHash(password)
		if strings.TrimSpace(claudeToken) != "" {
			u.ClaudeToken = strings.TrimSpace(claudeToken)
		}
		return nil
	})
	if err == nil {
		_ = os.Remove(a.setupCodePath())
	}
	return name, err
}
