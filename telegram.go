package main

// Telegram: one bot for the installation, one group per project. A group the bot is added to waits in the
// panel until it is linked to a project; from then on, what is written in the group goes to that project.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const tgMax = 4000

type Telegram struct {
	token  string
	base   string
	client *http.Client
	me     string // bot username, without @
	all    bool   // privacy mode off (BotFather /setprivacy): it reads every group message, admin or not
}

type tgChat struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

type tgUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	ReadsAll  bool   `json:"can_read_all_group_messages"` // getMe only
}

type tgMessage struct {
	MessageID       int        `json:"message_id"`
	Chat            tgChat     `json:"chat"`
	From            tgUser     `json:"from"`
	Text            string     `json:"text"`
	Caption         string     `json:"caption"`
	ReplyTo         *tgMessage `json:"reply_to_message"`
	MigrateToChatID int64      `json:"migrate_to_chat_id"`
	NewMembers      []tgUser   `json:"new_chat_members"`
}

type tgUpdate struct {
	UpdateID     int        `json:"update_id"`
	Message      *tgMessage `json:"message"`
	MyChatMember *struct {
		Chat          tgChat `json:"chat"`
		From          tgUser `json:"from"`
		NewChatMember struct {
			Status string `json:"status"`
		} `json:"new_chat_member"`
	} `json:"my_chat_member"`
}

func NewTelegram(token string) *Telegram {
	return &Telegram{token: token, base: "https://api.telegram.org", client: &http.Client{Timeout: 60 * time.Second}}
}

func (t *Telegram) call(method string, params map[string]any, out any) error {
	b, _ := json.Marshal(params)
	resp, err := t.client.Post(fmt.Sprintf("%s/bot%s/%s", t.base, t.token, method), "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeTg(resp.Body, out)
}

func decodeTg(r io.Reader, out any) error {
	var env struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
	}
	if err := json.NewDecoder(r).Decode(&env); err != nil {
		return err
	}
	if !env.OK {
		return fmt.Errorf("telegram: %s", env.Description)
	}
	if out != nil {
		return json.Unmarshal(env.Result, out)
	}
	return nil
}

func (t *Telegram) Send(chat int64, text string, replyTo int) (int, error) {
	if len(text) > tgMax {
		text = text[:tgMax] + "…"
	}
	p := map[string]any{"chat_id": chat, "text": text, "disable_web_page_preview": true}
	if replyTo != 0 {
		p["reply_to_message_id"] = replyTo
	}
	var m tgMessage
	err := t.call("sendMessage", p, &m)
	return m.MessageID, err
}

func (t *Telegram) SendFile(chat int64, name string, data []byte, replyTo int) error {
	if len(data) > 50<<20 {
		return fmt.Errorf("too big for Telegram (50 MB)")
	}
	method, field := "sendDocument", "document"
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".webp":
		method, field = "sendPhoto", "photo"
	case ".mp4", ".webm":
		method, field = "sendVideo", "video"
	case ".gif":
		method, field = "sendAnimation", "animation"
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("chat_id", fmt.Sprint(chat))
	if replyTo != 0 {
		_ = w.WriteField("reply_to_message_id", fmt.Sprint(replyTo))
	}
	_ = w.WriteField("caption", name)
	fw, _ := w.CreateFormFile(field, name)
	if _, err := fw.Write(data); err != nil {
		return err
	}
	_ = w.Close()
	resp, err := t.client.Post(fmt.Sprintf("%s/bot%s/%s", t.base, t.token, method), w.FormDataContentType(), &body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeTg(resp.Body, nil)
}

// ----------------------------------------------------------------------------- receiving

func (a *App) PollTelegram(t *Telegram, stop <-chan struct{}) {
	var me tgUser
	if err := t.call("getMe", nil, &me); err == nil {
		t.me, t.all = me.Username, me.ReadsAll
		a.checkGroups(t, me.ID)
	}
	for {
		select {
		case <-stop:
			return
		default:
		}
		var offset int
		a.S.View(func(d *data) { offset = d.TgOffset })
		var ups []tgUpdate
		select {
		case <-stop:
			return
		default:
		}
		err := t.call("getUpdates", map[string]any{"offset": offset, "timeout": 30,
			"allowed_updates": []string{"message", "my_chat_member"}}, &ups)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[telegram] %v\n", err)
			time.Sleep(15 * time.Second)
			continue
		}
		for _, u := range ups {
			_ = a.S.Do(func(d *data) error { d.TgOffset = u.UpdateID + 1; return nil })
			a.HandleUpdate(u)
		}
	}
}

func displayName(u tgUser) string {
	if u.Username != "" {
		return "@" + u.Username
	}
	return u.FirstName
}

// HandleUpdate: a group to link, a command, a reply, a message for a project.
func (a *App) HandleUpdate(u tgUpdate) {
	if m := u.MyChatMember; m != nil && (m.Chat.Type == "group" || m.Chat.Type == "supergroup") {
		switch m.NewChatMember.Status {
		case "member", "administrator", "restricted":
			a.seeGroup(m.Chat, displayName(m.From))
			_ = a.S.Do(func(d *data) error { d.setChatAdmin(m.Chat.ID, m.NewChatMember.Status == "administrator"); return nil })
		case "left", "kicked":
			_ = a.S.Do(func(d *data) error {
				delete(d.ChatAdmin, m.Chat.ID)
				d.RemoveGroup(m.Chat.ID)
				if p := d.ProjectByChat(m.Chat.ID); p != nil {
					p.ChatID, p.ChatTitle = 0, ""
					d.Note(p.Name, a.T("tg.removed"))
				}
				return nil
			})
		}
		return
	}
	msg := u.Message
	if msg == nil {
		return
	}
	if msg.MigrateToChatID != 0 { // a group became a supergroup: new id, same group
		_ = a.S.Do(func(d *data) error {
			if p := d.ProjectByChat(msg.Chat.ID); p != nil {
				p.ChatID = msg.MigrateToChatID
			}
			if v, ok := d.ChatAdmin[msg.Chat.ID]; ok {
				delete(d.ChatAdmin, msg.Chat.ID)
				d.setChatAdmin(msg.MigrateToChatID, v)
			}
			for _, g := range d.Groups {
				if g.ChatID == msg.Chat.ID {
					g.ChatID = msg.MigrateToChatID
				}
			}
			return nil
		})
		return
	}
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		text = strings.TrimSpace(msg.Caption)
	}
	if msg.Chat.Type == "private" {
		a.reply(msg.Chat.ID, "", fmt.Sprintf(a.T("tg.private"), msg.From.ID))
		return
	}
	var p *Project
	a.S.View(func(d *data) {
		if pp := d.ProjectByChat(msg.Chat.ID); pp != nil {
			cp := *pp
			p = &cp
		}
	})
	if p == nil {
		if code, ok := startParam(text); ok && a.linkByCode(msg.Chat, code) {
			return
		}
		a.seeGroup(msg.Chat, displayName(msg.From))
		if strings.HasPrefix(text, "/") {
			a.reply(msg.Chat.ID, "", a.T("tg.notlinked"))
		}
		return
	}
	if text == "" {
		return
	}
	if strings.HasPrefix(text, "/") {
		a.command(p, msg, text)
		return
	}
	replyTo := 0
	if msg.ReplyTo != nil {
		a.S.View(func(d *data) {
			for _, o := range d.Outbox {
				if o.ChatID == msg.Chat.ID && o.TgID == msg.ReplyTo.MessageID {
					replyTo = o.RunID
				}
			}
		})
	}
	var state string
	_ = a.S.Do(func(d *data) error {
		d.AddEvent(p.Name, "telegram", displayName(msg.From), text, replyTo)
		state = a.State(d, d.Project(p.Name))
		return nil
	})
	if state != "idle" { // it waits: say why, so nobody wonders
		a.reply(msg.Chat.ID, p.Name, fmt.Sprintf(a.T("tg.queued"), a.T("state."+state)))
	}
	a.Wake()
}

func (a *App) seeGroup(c tgChat, by string) {
	_ = a.S.Do(func(d *data) error {
		if d.ProjectByChat(c.ID) != nil {
			return nil
		}
		for _, g := range d.Groups {
			if g.ChatID == c.ID {
				g.Title, g.Seen = c.Title, time.Now()
				return nil
			}
		}
		d.Groups = append(d.Groups, &Group{ChatID: c.ID, Title: c.Title, AddedBy: by, Seen: time.Now()})
		return nil
	})
}

func (a *App) reply(chat int64, project, text string) {
	_ = a.S.Do(func(d *data) error { d.Send(chat, project, 0, text); return nil })
}

func (a *App) command(p *Project, msg *tgMessage, text string) {
	f := strings.Fields(text)
	cmd := strings.ToLower(strings.SplitN(f[0], "@", 2)[0])
	arg := strings.TrimSpace(strings.TrimPrefix(text, f[0]))
	say := func(s string) { a.reply(msg.Chat.ID, p.Name, s) }
	switch cmd {
	case "/status", "/stato", "/recap":
		var s string
		a.S.View(func(d *data) { s = a.Recap(d, d.Project(p.Name)) })
		say(s)
	case "/run", "/vai":
		body := arg
		if body == "" {
			body = a.T("timer.default")
		}
		_ = a.S.Do(func(d *data) error { d.AddEvent(p.Name, "command", displayName(msg.From), body, 0); return nil })
		a.Wake()
		say(a.T("tg.runqueued"))
	case "/open", "/apri", "/stepin", "/intervieni":
		now := arg == "now" || arg == "subito" || cmd == "/stepin" || cmd == "/intervieni"
		go func() { // it can take a minute (a run to stop): the answer comes when it is open
			if _, err := a.OpenSession(p.Name, now); err != nil {
				say("⚠️ " + err.Error())
				return
			}
			if warn := a.RemoteCheck(p.Name, 10*time.Second); warn != "" {
				say(warn)
				return
			}
			say(fmt.Sprintf(a.T("session.ready"), p.Name, a.Cfg.IdleClose))
		}()
	case "/close", "/chiudi":
		if !sessionOpen(p.Name) {
			say(a.T("session.none"))
			return
		}
		a.CloseSession(p.Name)
	case "/pause", "/pausa":
		_ = a.S.Do(func(d *data) error { d.Project(p.Name).Paused = true; return nil })
		say(a.T("tg.paused"))
	case "/resume", "/riprendi":
		_ = a.S.Do(func(d *data) error { d.Project(p.Name).Paused = false; return nil })
		a.Wake()
		say(a.T("tg.resumed"))
	case "/new", "/nuova":
		_ = a.S.Do(func(d *data) error { d.Project(p.Name).Conversation = ""; return nil })
		say(a.T("tg.newconv"))
	default:
		say(a.T("tg.help"))
	}
}

// ----------------------------------------------------------------------------- sending

// Deliver the outbox: replies, reports, recaps. Its own loop, so nothing waits for a run to end.
func (a *App) Deliver() {
	tg := a.bot()
	if tg == nil {
		return
	}
	var todo []Message
	now := time.Now()
	a.S.View(func(d *data) {
		for _, m := range d.Outbox {
			if m.Status == "pending" && !m.RetryAt.After(now) {
				todo = append(todo, *m)
			}
		}
	})
	for _, m := range todo {
		id, err := tg.Send(m.ChatID, m.Text, 0)
		_ = a.S.Do(func(d *data) error {
			for _, o := range d.Outbox {
				if o.ID != m.ID {
					continue
				}
				if err != nil {
					o.Attempts++
					o.RetryAt = time.Now().Add(time.Duration(30<<min(o.Attempts-1, 6)) * time.Second)
					if o.Attempts >= 6 {
						o.Status = "failed"
					}
				} else {
					o.Status, o.TgID = "sent", id
				}
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "[telegram] send: %v\n", err)
			continue
		}
		owner := ""
		a.S.View(func(d *data) {
			if p := d.Project(m.Project); p != nil {
				owner = p.Owner
			}
		})
		for _, f := range m.Files {
			b, err := a.readAs(owner, f) // the owner's file: read as them
			if err == nil {
				err = tg.SendFile(m.ChatID, filepath.Base(f), b, id)
			}
			if err != nil {
				_, _ = tg.Send(m.ChatID, fmt.Sprintf("⚠️ %s: %v", filepath.Base(f), err), id)
			}
		}
	}
}

func (a *App) DeliverLoop(stop <-chan struct{}) {
	for {
		a.Deliver()
		select {
		case <-stop:
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (d *data) setChatAdmin(chat int64, admin bool) {
	if d.ChatAdmin == nil {
		d.ChatAdmin = map[int64]bool{}
	}
	d.ChatAdmin[chat] = admin
}

// checkGroups: asks Telegram what the bot is in each known group (linked or waiting), once at start.
func (a *App) checkGroups(t *Telegram, botID int64) {
	var chats []int64
	a.S.View(func(d *data) {
		for _, p := range d.Projects {
			if p.ChatID != 0 {
				chats = append(chats, p.ChatID)
			}
		}
		for _, g := range d.Groups {
			chats = append(chats, g.ChatID)
		}
	})
	for _, c := range chats {
		var m struct {
			Status string `json:"status"`
		}
		if err := t.call("getChatMember", map[string]any{"chat_id": c, "user_id": botID}, &m); err != nil {
			continue
		}
		_ = a.S.Do(func(d *data) error {
			if m.Status == "left" || m.Status == "kicked" {
				delete(d.ChatAdmin, c)
			} else {
				d.setChatAdmin(c, m.Status == "administrator")
			}
			return nil
		})
	}
}

// groupState: "admin" when the bot reads every message of a group (it is an administrator there, or its
// privacy mode is off: readsAll), "member" when it is only a member somewhere, "" when it is in no group.
func (d *data) groupState(readsAll bool) string {
	st := ""
	for _, admin := range d.ChatAdmin {
		if admin || readsAll {
			return "admin"
		}
		st = "member"
	}
	return st
}

// startParam: the parameter of "/start@bot CODE" (or "/start CODE"), which Telegram sends to the group when
// the bot is added through a t.me/<bot>?startgroup=CODE link.
func startParam(text string) (string, bool) {
	f := strings.Fields(text)
	if len(f) != 2 || (f[0] != "/start" && !strings.HasPrefix(f[0], "/start@")) {
		return "", false
	}
	return f[1], true
}

// linkByCode: the group becomes the project whose "Add to Telegram" link carried this code (if that project
// has no group yet); the code is then spent.
func (a *App) linkByCode(c tgChat, code string) bool {
	linked := ""
	_ = a.S.Do(func(d *data) error {
		for _, p := range d.Projects {
			if p.LinkCode != "" && p.LinkCode == code && p.ChatID == 0 && d.ProjectByChat(c.ID) == nil {
				p.ChatID, p.ChatTitle, p.LinkCode = c.ID, c.Title, ""
				d.RemoveGroup(c.ID)
				d.Note(p.Name, fmt.Sprintf(a.UI("tg.linked"), c.Title))
				d.Send(c.ID, p.Name, 0, fmt.Sprintf(a.T("tg.hello"), p.Name))
				linked = p.Name
			}
		}
		return nil
	})
	return linked != ""
}
