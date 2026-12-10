package main

// Settings changed from the panel (Settings page): the Telegram bot, the Claude token for the runs, the language
// of Telegram and of the agent. They live in the store and win over the environment; the bot restarts by itself.

import (
	"fmt"
	"strings"
	"sync"
)

var tgMu sync.Mutex

// bot: the Telegram bot now (nil without one).
func (a *App) bot() *Telegram {
	tgMu.Lock()
	defer tgMu.Unlock()
	return a.tg
}

// The settings are copied out of the store (loadSettings, SaveSettings) so that reading one never takes the
// store's lock: texts are asked for while the store is locked.
var (
	setMu sync.RWMutex
	sets  = map[string]string{}
)

func (a *App) loadSettings() {
	m := map[string]string{}
	a.S.View(func(d *data) {
		for k, v := range d.Settings {
			m[k] = v
		}
	})
	setMu.Lock()
	sets = m
	setMu.Unlock()
}

func (a *App) setting(key, fallback string) string {
	setMu.RLock()
	v := sets[key]
	setMu.RUnlock()
	if v == "" {
		return fallback
	}
	return v
}

func (a *App) lang() string        { return a.setting("lang", a.Cfg.Lang) }
func (a *App) claudeToken() string { return a.setting("claude_token", "") }

// StartTelegram (re)starts the bot with the token in the settings or in the environment.
func (a *App) StartTelegram() {
	token := a.setting("tg_token", a.Cfg.TgToken)
	tgMu.Lock()
	if a.tgStop != nil {
		close(a.tgStop)
		a.tgStop = nil
	}
	a.tg = nil
	if token != "" {
		a.tg = NewTelegram(token)
		if a.tgBase != "" {
			a.tg.base = a.tgBase
		}
		a.tgStop = make(chan struct{})
		go a.PollTelegram(a.tg, a.tgStop)
	}
	tgMu.Unlock()
}

// SaveSettings: empty fields keep what is there; a new bot token is checked with Telegram first.
func (a *App) SaveSettings(tgToken, claudeToken, lang string, clearClaude bool) error {
	tgToken, claudeToken = strings.TrimSpace(tgToken), strings.TrimSpace(claudeToken)
	if tgToken != "" {
		t := NewTelegram(tgToken)
		if a.tgBase != "" {
			t.base = a.tgBase
		}
		var me tgUser
		if err := t.call("getMe", nil, &me); err != nil {
			return fmt.Errorf("Telegram refused that token: %v", err)
		}
	}
	if lang != "it" {
		lang = "en"
	}
	err := a.S.Do(func(d *data) error {
		if d.Settings == nil {
			d.Settings = map[string]string{}
		}
		if tgToken != "" {
			d.Settings["tg_token"] = tgToken
		}
		if claudeToken != "" {
			d.Settings["claude_token"] = claudeToken
		}
		if clearClaude {
			delete(d.Settings, "claude_token")
		}
		d.Settings["lang"] = lang
		return nil
	})
	a.loadSettings()
	if err == nil && tgToken != "" {
		a.StartTelegram()
	}
	return err
}
