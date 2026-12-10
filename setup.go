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
)

func (a *App) setupCodePath() string { return filepath.Join(a.Cfg.Data, "setup-code") }

// needsSetup: no password in the environment nor in the settings.
func (a *App) needsSetup() bool {
	return a.Cfg.Password == "" && a.setting("password_hash", "") == "" && !a.Cfg.Open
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
	if a.Cfg.Password != "" && hmac.Equal([]byte(pw), []byte(a.Cfg.Password)) {
		return true
	}
	stored := a.setting("password_hash", "")
	salt, _, ok := strings.Cut(stored, ":")
	return ok && hmac.Equal([]byte(hashPassword(pw, salt)), []byte(stored))
}

// FinishSetup: the code must match; then the password (and what else was given) is saved.
func (a *App) FinishSetup(code, password, tgToken, claudeToken, lang string) error {
	if !a.needsSetup() {
		return fmt.Errorf("already set up")
	}
	if !hmac.Equal([]byte(strings.ToUpper(strings.TrimSpace(code))), []byte(a.SetupCode())) {
		return fmt.Errorf("wrong setup code: it is printed by `notturno install` and in ~/.notturno/setup-code")
	}
	if len(password) < 8 {
		return fmt.Errorf("the password needs at least 8 characters")
	}
	if err := a.SaveSettings(tgToken, claudeToken, lang, false); err != nil {
		return err
	}
	salt := make([]byte, 12)
	_, _ = rand.Read(salt)
	err := a.S.Do(func(d *data) error {
		if d.Settings == nil {
			d.Settings = map[string]string{}
		}
		d.Settings["password_hash"] = hashPassword(password, hex.EncodeToString(salt))
		return nil
	})
	a.loadSettings()
	if err == nil {
		_ = os.Remove(a.setupCodePath())
	}
	return err
}
