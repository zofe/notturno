package main

// Telegram: one bot for the installation; each person connects their own private chat with it (My account).
// Reports and recaps of all their projects arrive there; commands act on Notturno, not on the agents.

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
}

type tgMessage struct {
	MessageID  int        `json:"message_id"`
	Chat       tgChat     `json:"chat"`
	From       tgUser     `json:"from"`
	Text       string     `json:"text"`
	Caption    string     `json:"caption"`
	ReplyTo    *tgMessage `json:"reply_to_message"`
	NewMembers []tgUser   `json:"new_chat_members"`
}

type tgUpdate struct {
	UpdateID int        `json:"update_id"`
	Message  *tgMessage `json:"message"`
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
		t.me = me.Username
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
			"allowed_updates": []string{"message"}}, &ups)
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

// HandleUpdate: everything happens in private chats; a group only gets told so.
func (a *App) HandleUpdate(u tgUpdate) {
	msg := u.Message
	if msg == nil {
		return
	}
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		text = strings.TrimSpace(msg.Caption)
	}
	if msg.Chat.Type == "private" {
		a.privateChat(msg, text)
		return
	}
	if strings.HasPrefix(text, "/") { // groups are no longer used: point to the private chat
		a.reply(msg.Chat.ID, "", a.T("tg.nogroups"))
	}
}

func (a *App) reply(chat int64, project, text string) {
	_ = a.S.Do(func(d *data) error { d.Send(chat, project, 0, text); return nil })
}

func (a *App) command(p *Project, msg *tgMessage, text string) {
	f := strings.Fields(text)
	cmd := strings.ToLower(strings.SplitN(f[0], "@", 2)[0])
	arg := strings.TrimSpace(strings.TrimPrefix(text, f[0]))
	say := func(s string) { // the chat holds all the person's projects: say which one
		if !strings.Contains(s, p.Name) {
			s = p.Name + " · " + s
		}
		a.reply(msg.Chat.ID, p.Name, s)
	}
	switch cmd {
	case "/status", "/stato", "/recap":
		var s string
		a.S.View(func(d *data) { s = a.Recap(d, d.Project(p.Name)) })
		say(s)
	case "/goals", "/obiettivi":
		say(a.goalsText(p))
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
			say(a.readyText(p.Name, a.T))
		}()
	case "/close", "/chiudi":
		if !sessionOpen(p.Name) {
			say(a.T("session.none"))
			return
		}
		a.CloseSession(p.Name)
	case "/pause", "/pausa":
		_ = a.S.Do(func(d *data) error { d.Project(p.Name).Paused = true; return nil })
		say(fmt.Sprintf(a.T("tg.paused"), p.Name))
	case "/resume", "/riprendi":
		_ = a.S.Do(func(d *data) error { d.Project(p.Name).Paused = false; return nil })
		a.Wake()
		say(a.T("tg.resumed"))
	case "/new", "/nuova":
		_ = a.S.Do(func(d *data) error { d.Project(p.Name).Conversation = ""; return nil })
		say(a.T("tg.newconv"))
	default:
		a.reply(msg.Chat.ID, "", a.T("tg.phelp"))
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

// ----------------------------------------------------------------------------- your chat with the bot

// privateChat: each person talks with Notturno in their own chat with the bot (reports and recaps of all their
// projects arrive there). Commands act on Notturno; the agents are talked to in the Claude app.
func (a *App) privateChat(msg *tgMessage, text string) {
	chat := msg.Chat.ID
	var u *User
	a.S.View(func(d *data) {
		for _, x := range d.Users {
			if x.TgChat == chat {
				cp := *x
				u = &cp
			}
		}
	})
	if u == nil {
		if code, ok := startParam(text); ok && a.connectChat(chat, displayName(msg.From), code) {
			return
		}
		a.reply(chat, "", fmt.Sprintf(a.T("tg.pconnect"), a.panelURL()+"/account"))
		return
	}
	if !strings.HasPrefix(text, "/") {
		if msg.ReplyTo != nil && text != "" {
			a.replyRun(u, msg, text)
			return
		}
		a.reply(chat, "", a.T("tg.plain"))
		return
	}
	f := strings.Fields(text)
	cmd := strings.ToLower(strings.SplitN(f[0], "@", 2)[0])
	var mine []*Project
	a.S.View(func(d *data) {
		for _, p := range d.projectsOf(d.User(u.Name)) {
			if p.Special != "" { // the supervisor has its own page, not Telegram
				continue
			}
			cp := *p
			mine = append(mine, &cp)
		}
	})
	switch cmd {
	case "/start", "/help", "/aiuto":
		a.reply(chat, "", a.T("tg.phelp"))
		return
	case "/status", "/stato":
		if len(f) == 1 {
			var b strings.Builder
			a.S.View(func(d *data) {
				for _, p := range mine {
					fmt.Fprintf(&b, "%s · %s", p.Name, a.T("state."+a.State(d, d.Project(p.Name))))
					if n := d.NextFire(p.Name); n != nil {
						fmt.Fprintf(&b, " · %s %s", a.T("p.nextat"), n.Format("15:04"))
					}
					b.WriteString("\n")
				}
			})
			a.S.View(func(d *data) {
				if l := a.limitsLine(d.limitsOf(u.Name), a.lang()); l != "" && b.Len() > 0 {
					b.WriteString("◔ Claude: " + l + "\n")
				}
			})
			if b.Len() == 0 {
				b.WriteString(a.T("tg.noprojects"))
			}
			a.reply(chat, "", strings.TrimSpace(b.String()))
			return
		}
	}
	switch cmd {
	case "/status", "/stato", "/recap", "/goals", "/obiettivi", "/run", "/vai", "/open", "/apri", "/stepin", "/intervieni",
		"/close", "/chiudi", "/pause", "/pausa", "/resume", "/riprendi", "/new", "/nuova":
	default:
		a.reply(chat, "", a.T("tg.phelp"))
		return
	}
	// the other commands name a project: /run project-name [what]
	var p *Project
	rest := ""
	if len(f) > 1 {
		for _, x := range mine {
			if x.Name == f[1] {
				p = x
			}
		}
		rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(text, f[0]), " "+f[1]))
	}
	if p == nil && len(mine) == 1 {
		p, rest = mine[0], strings.TrimSpace(strings.TrimPrefix(text, f[0]))
	}
	if p == nil {
		var names []string
		for _, x := range mine {
			names = append(names, x.Name)
		}
		a.reply(chat, "", fmt.Sprintf(a.T("tg.pwhich"), cmd, strings.Join(names, ", ")))
		return
	}
	a.command(p, msg, strings.TrimSpace(cmd+" "+rest))
}

const (
	goalsShown = 5   // open goals /goals lists
	goalsCutAt = 120 // characters of one goal
)

// goalsText: /goals, the open goals of the project's goals file: the first five, each cut at 120 characters.
func (a *App) goalsText(p *Project) string {
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
	if err != nil {
		return fmt.Sprintf(a.T("tg.nogoalsfile"), p.GoalsFile)
	}
	var open []string
	for _, l := range strings.Split(string(b), "\n") {
		if m := reGoal.FindStringSubmatch(l); m != nil && m[1] == " " {
			open = append(open, strings.TrimSpace(m[2]))
		}
	}
	if len(open) == 0 {
		return a.T("tg.nogoals")
	}
	var out strings.Builder
	fmt.Fprintf(&out, a.T("tg.goals"), len(open))
	for i, g := range open {
		if i == goalsShown {
			fmt.Fprintf(&out, "\n"+a.T("tg.moregoals"), len(open)-goalsShown)
			break
		}
		if r := []rune(g); len(r) > goalsCutAt {
			g = string(r[:goalsCutAt]) + "…"
		}
		out.WriteString("\n☐ " + g)
	}
	return out.String()
}

// replyRun: replying to one of the bot's messages is a request to that message's project, as if you had written
// /run <project> <text>; if the message was a report, the agent is told which run you answer. The bot's messages are
// kept for two weeks (store.go): an older one, or one that belongs to no project, says so.
func (a *App) replyRun(u *User, msg *tgMessage, body string) {
	chat := msg.Chat.ID
	project, run, stale := "", 0, false
	a.S.View(func(d *data) {
		for _, m := range d.Outbox {
			if m.ChatID != chat || m.TgID != msg.ReplyTo.MessageID || m.Project == "" {
				continue
			}
			for _, p := range d.projectsOf(d.User(u.Name)) {
				if p.Name == m.Project {
					project, run = p.Name, m.RunID
					// You opened its terminal after this message: what it asked may be settled already.
					stale = p.LastSession.After(m.Created)
				}
			}
		}
	})
	if project == "" {
		a.reply(chat, "", a.T("tg.replyunknown"))
		return
	}
	if stale {
		a.reply(chat, project, fmt.Sprintf(a.T("tg.replystale"), project))
		return
	}
	_ = a.S.Do(func(d *data) error { d.AddEvent(project, "command", displayName(msg.From), body, run); return nil })
	a.Wake()
	a.reply(chat, project, project+" · "+a.T("tg.runqueued"))
}

// connectChat: the private chat that sent /start CODE becomes the chat of the person whose code it is.
func (a *App) connectChat(chat int64, who, code string) bool {
	name := ""
	_ = a.S.Do(func(d *data) error {
		for _, u := range d.Users {
			if u.TgCode != "" && u.TgCode == code {
				u.TgChat, u.TgName, u.TgCode = chat, who, ""
				name = u.Name
			}
		}
		return nil
	})
	if name == "" {
		return false
	}
	a.reply(chat, "", fmt.Sprintf(a.T("tg.phello"), name))
	return true
}

// startParam: the parameter of "/start CODE", which Telegram sends when the chat is opened through a
// t.me/<bot>?start=CODE link (the Connect Telegram button).
func startParam(text string) (string, bool) {
	f := strings.Fields(text)
	if len(f) != 2 || (f[0] != "/start" && !strings.HasPrefix(f[0], "/start@")) {
		return "", false
	}
	return f[1], true
}
