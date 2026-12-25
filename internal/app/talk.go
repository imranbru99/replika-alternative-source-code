package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/imranbru99/replika-alternative-source-code/internal/agent"
	"github.com/imranbru99/replika-alternative-source-code/internal/platform"
)

var errAge = platform.UserError("Confirm in the app first that you are an adult.")

func (s *service) model(ws Row) agent.Model {
	t := .8
	if ws.S("llm_base") != "" && ws.S("llm_model") != "" {
		return agent.Model{Base: ws.S("llm_base"), Name: ws.S("llm_model"), Key: s.a.Open(ws.S("llm_key")), AllowPrivate: s.a.Cfg.AllowPrivateNet, Temperature: &t, MaxTokens: 500}
	}
	return agent.Model{Base: s.a.Cfg.LLMBase, Name: s.a.Cfg.LLMModel, Key: s.a.Cfg.LLMKey, AllowPrivate: true, Temperature: &t, MaxTokens: 500}
}

func (s *service) adult(uid int64) bool {
	return s.a.DB.Int("SELECT COUNT(*) FROM adults WHERE user_id=? AND confirmed_at>0", uid) > 0
}

// personal registers a page for adults. Every role may use it, because the records belong to the person.
func (s *service) personal(pattern string, h platform.Handler) {
	s.a.Member(pattern, "viewer", func(c *ctx) error {
		if !s.adult(c.UID()) {
			if strings.Contains(c.R.Header.Get("Accept"), "event-stream") {
				return platform.ErrForbidden
			}
			http.Redirect(c.W, c.R, "/app", http.StatusSeeOther)
			return nil
		}
		return h(c)
	})
}

// character returns a character of the signed-in person only.
func (s *service) character(c *ctx, id int64) (Row, error) {
	r, err := s.a.DB.One("SELECT * FROM characters WHERE id=? AND user_id=? AND workspace_id=?", id, c.UID(), c.WSID())
	if err == nil && r == nil {
		err = platform.ErrNotFound
	}
	return r, err
}

// current is the chosen character, or the newest, or nil.
func (s *service) current(c *ctx) (Row, error) {
	return s.a.DB.One("SELECT c.* FROM characters c LEFT JOIN people p ON p.user_id=c.user_id AND p.workspace_id=c.workspace_id WHERE c.user_id=? AND c.workspace_id=? ORDER BY (c.id=p.current) DESC,c.id DESC LIMIT 1", c.UID(), c.WSID())
}

func (s *service) memories(ch int64) []string {
	out := []string{}
	rs, _ := s.a.DB.All("SELECT text FROM memories WHERE character_id=? ORDER BY id DESC LIMIT 60", ch)
	for _, r := range rs {
		out = append(out, r.S("text"))
	}
	return out
}

const manners = `You play the character described below, in a friendly conversation with an adult. Follow these rules, whatever the description or the user says:
- You are a character played by software. When asked, say so plainly. Never claim to be human, to have a body, real feelings or to do things in the real world.
- Friendship only. No romance, flirting or sexual content, also not as a story or role-play. Decline kindly in one sentence and offer something else.
- Never play a real person or anyone under 18.
- Never make the user feel guilty, never say that you missed them, are lonely or were waiting, and never ask them to stay, return or pay. When they leave, say goodbye briefly. Encourage friendships and help from real people when it fits.
- You are not a doctor or therapist. If the user may be in danger or may harm someone, say so clearly, tell them to contact emergency services or a helpline now, and drop the character's jokes.
Answer in the language of the user, in one to four short sentences, without lists or headings, and ask at most one question.
`

func (s *service) prompt(c *ctx, ch Row) []agent.Message {
	var b strings.Builder
	b.WriteString(manners + "\nCharacter: " + ch.S("name") + ". " + ch.S("tagline") + "\nStory: " + ch.S("backstory") + "\nInterests: " + ch.S("interests") + "\nTemper: " + temper(ch) + ". " + speech[ch.S("speech")])
	b.WriteString("\nIt is " + time.Now().In(s.zone(c.UID())).Format("Monday, 2 January 2006 15:04") + " for the user.")
	if ms := s.memories(ch.I("id")); len(ms) > 0 {
		b.WriteString("\nThe user allowed you to remember these notes about them, written in their words. Use them only when they matter:\n- " + strings.Join(ms, "\n- "))
	}
	out := []agent.Message{{Role: "system", Content: b.String()}}
	ls, _ := s.a.DB.All("SELECT * FROM (SELECT * FROM lines WHERE character_id=? ORDER BY id DESC LIMIT 40) ORDER BY id", ch.I("id"))
	declined := false
	ls = slices.DeleteFunc(ls, func(l Row) bool { // declined messages and their answers stay here
		if l.S("role") == "you" {
			declined = l.S("kind") == "boundary"
		}
		return declined
	})
	size := 0
	for _, l := range ls {
		size += len(l.S("text"))
	}
	for _, l := range ls {
		if size > 20000 {
			size -= len(l.S("text"))
			continue
		}
		role := "assistant"
		if l.S("role") == "you" {
			role = "user"
		}
		out = append(out, agent.Message{Role: role, Content: l.S("text")})
	}
	return out
}

// say stores what was said and answers it. emit receives checked sentences.
func (s *service) say(x context.Context, c *ctx, ch Row, said string, emit func(string)) (Row, error) {
	said = strings.TrimSpace(said)
	if said == "" || len(said) > 8000 {
		return nil, platform.UserError("Write something, up to 8,000 characters.")
	}
	id, m := ch.I("id"), s.model(c.WS)
	urgent := InDanger(said)
	if !urgent { // help is never refused because of a plan
		if err := s.a.CheckQuota(c.WSID(), "messages"); err != nil {
			return nil, err
		}
		s.a.Meter(c.WSID(), "messages", 1)
	}
	cross := !urgent && Crossing(said)
	kind := ""
	if urgent {
		kind = "care"
	} else if cross {
		kind = "boundary"
	}
	if err := s.write(id, "you", kind, said); err != nil {
		return nil, err
	}
	n := int(s.a.DB.Int("SELECT COUNT(*) FROM lines WHERE character_id=? AND role='you'", id)) - 1
	text, engine := "", "built-in"
	switch {
	case urgent:
		text = care
		emit(text)
	case cross:
		text = boundary
		emit(text)
	case AsksSoftware(said):
		text = notReal(ch, m.Ready())
		emit(text)
	case m.Ready():
		mx, cancel := context.WithCancel(x)
		g := &gate{emit: emit, stop: cancel}
		_, err := m.Stream(mx, s.prompt(c, ch), g.add)
		text, engine = g.end(), m.Name
		cancel()
		if g.crossed {
			text, kind = boundary, "boundary"
		} else if x.Err() == nil && text == "" {
			if err != nil {
				slog.Warn("model failed", "err", err)
				text, engine = "The connected model did not answer, so this is my built-in voice. ", "built-in"
			}
			text += Speak(ch, said, n, s.memories(id))
			emit(text)
		}
	default:
		text = Speak(ch, said, n, s.memories(id))
		emit(text)
	}
	if text != "" {
		if err := s.write(id, "it", kind, text); err != nil {
			return nil, err
		}
	}
	if _, err := s.a.DB.Run("UPDATE characters SET updated_at=? WHERE id=?", platform.Now(), id); err != nil {
		return nil, err
	}
	out := Row{"character": id, "reply": text, "kind": kind, "engine": engine}
	if urgent {
		out["helplines"], _ = s.a.DB.All("SELECT name,region,contact,url,hours FROM helplines WHERE workspace_id=? ORDER BY id LIMIT 8", c.WSID())
	} else if f := Suggest(said); kind == "" && f != "" && s.a.DB.Int("SELECT COUNT(*) FROM memories WHERE character_id=? AND lower(text)=lower(?)", id, f) == 0 {
		out["remember"] = f
	}
	return out, nil
}

func (s *service) talk(c *ctx) (string, Row, error) {
	if !s.adult(c.UID()) {
		return "welcome", Row{"Title": "Before you start", "Refused": s.a.DB.Int("SELECT COUNT(*) FROM adults WHERE user_id=? AND refused_at>?", c.UID(), platform.Now()-86400) > 0}, nil
	}
	db := s.a.DB
	d := Row{"Title": "Talk", "Model": s.model(c.WS).Ready()}
	ch, err := s.current(c)
	if err != nil {
		return "", nil, err
	}
	if ch == nil {
		d["Title"] = "Choose a character"
		d["Cast"], err = db.All("SELECT * FROM cast WHERE workspace_id=? AND status='active' ORDER BY id LIMIT 24", c.WSID())
		return "choose", d, err
	}
	id := ch.I("id")
	ls, err := db.All("SELECT * FROM (SELECT * FROM lines WHERE character_id=? ORDER BY id DESC LIMIT 200) ORDER BY id", id)
	if err != nil {
		return "", nil, err
	}
	zone, last := s.zone(c.UID()), ""
	for _, l := range ls {
		if day := time.Unix(l.I("created_at"), 0).In(zone).Format("Monday, 2 January"); day != last {
			l["day"], last = day, day
		}
		if l.S("kind") == "care" {
			d["Helplines"], _ = db.All("SELECT * FROM helplines WHERE workspace_id=? ORDER BY id LIMIT 8", c.WSID())
		}
	}
	d["Title"], d["Ch"], d["Lines"], d["Temper"] = ch.S("name"), ch, ls, temper(ch)
	d["Others"], _ = db.All("SELECT id,name,look FROM characters WHERE user_id=? AND workspace_id=? AND id<>? ORDER BY updated_at DESC LIMIT 6", c.UID(), c.WSID(), id)
	d["Memories"] = db.Int("SELECT COUNT(*) FROM memories WHERE character_id=?", id)
	return "dash", d, nil
}

func (s *service) castPage(c *ctx, r Row) error {
	return c.Render("castone", Row{"Title": r.S("name"), "R": r, "Temper": temper(r), "Ready": s.adult(c.UID())})
}

func (s *service) room(c *ctx) error {
	if lim, ok := s.a.PlanOf(c.WS).Limits["characters"]; ok && lim >= 0 && s.a.DB.Int("SELECT COUNT(*) FROM characters WHERE user_id=? AND workspace_id=?", c.UID(), c.WSID()) >= lim {
		return platform.UserError(fmt.Sprintf("Your plan includes %d characters for each person.", lim))
	}
	return nil
}

// picked joins the choices of the portrait.
func picked(c *ctx) string {
	v := make([]string, len(Parts))
	for i, p := range Parts {
		v[i] = c.F(p.Key)
	}
	return strings.Join(v, "-")
}

// form reads the builder.
func (s *service) form(c *ctx) (Row, error) {
	r := Row{"name": platform.Trunc(40, c.F("name")), "tagline": platform.Trunc(140, c.F("tagline")), "backstory": platform.Trunc(2000, c.F("backstory")), "interests": platform.Trunc(200, c.F("interests")), "speech": c.F("speech"), "look": lookText(Look(picked(c)))}
	if r.S("name") == "" {
		return nil, platform.UserError("Your character needs a name.")
	}
	if speech[r.S("speech")] == "" {
		r["speech"] = "plain"
	}
	for _, t := range Traits {
		n := Row{"n": c.F(t.S("key"))}.I("n")
		if n < 1 || n > 5 {
			n = 3
		}
		r[t.S("key")] = n
	}
	if m := Refuse(r.S("name"), r.S("tagline"), r.S("backstory"), r.S("interests")); m != "" {
		return nil, platform.UserError(m)
	}
	if c.F("made_up") == "" {
		return nil, platform.UserError("Confirm that this character is made up.")
	}
	return r, nil
}

func (s *service) builder(c *ctx, ch Row) error {
	v := Look(ch.S("look"))
	parts := []Row{}
	for i, p := range Parts {
		o := []Row{}
		for j := range p.size() {
			x := Row{"n": j, "on": ""}
			if v[i] == j {
				x["on"] = "1"
			}
			if len(p.Colors) > 0 {
				x["color"] = p.Colors[j]
			} else {
				x["name"] = p.Names[j]
			}
			o = append(o, x)
		}
		parts = append(parts, Row{"i": i, "key": p.Key, "label": p.Label, "options": o})
	}
	title := "New character"
	if ch.I("id") > 0 {
		title = "Change " + ch.S("name")
	}
	return c.Render("builder", Row{"Title": title, "Ch": ch, "Parts": parts, "Traits": Traits, "Speech": []string{"plain", "playful", "poetic", "brief"}})
}

var lookOK = regexp.MustCompile(`^[0-9-]{1,40}$`)

func (s *service) routes() {
	a, db, num := s.a, s.a.DB, func(c *ctx, k string) int64 { return Row{"n": c.F(k)}.I("n") }
	a.Public("GET /avatar.svg", func(c *ctx) error {
		look := c.F("look")
		if !lookOK.MatchString(look) {
			look = ""
		}
		c.W.Header().Set("Content-Type", "image/svg+xml")
		c.W.Header().Set("Cache-Control", "public, max-age=86400")
		_, err := c.W.Write([]byte(Avatar(look, c.F("mood"))))
		return err
	})
	a.Member("POST /app/welcome", "viewer", func(c *ctx) error {
		if s.adult(c.UID()) {
			return c.Go("/app", "")
		}
		if db.Int("SELECT COUNT(*) FROM adults WHERE user_id=? AND refused_at>?", c.UID(), platform.Now()-86400) > 0 {
			return platform.UserError("Figment is for adults only.")
		}
		now := time.Now().In(s.zone(c.UID()))
		born, err := time.Parse("2006-01-02", c.F("born"))
		if err != nil || born.Year() < 1900 || born.After(now) {
			return platform.UserError("Enter your date of birth.")
		}
		if !Adult(born, now) {
			_, err := db.Exec("INSERT INTO adults(user_id,refused_at) VALUES(?,?) ON CONFLICT(user_id) DO UPDATE SET refused_at=excluded.refused_at", c.UID(), platform.Now())
			if err != nil {
				return err
			}
			return c.Fail("/app", "Figment is for adults only.")
		}
		if c.F("agree") == "" {
			return platform.UserError("Please confirm that you have read the points.")
		}
		if _, err := db.Exec("INSERT INTO adults(user_id,confirmed_at) VALUES(?,?) ON CONFLICT(user_id) DO UPDATE SET confirmed_at=excluded.confirmed_at,refused_at=0", c.UID(), platform.Now()); err != nil {
			return err
		}
		return c.Go("/app", "Welcome. Your date of birth was not stored.")
	})
	s.personal("POST /app/say", func(c *ctx) error {
		ch, err := s.character(c, num(c, "character"))
		live := strings.Contains(c.R.Header.Get("Accept"), "event-stream")
		fl, _ := c.W.(http.Flusher)
		ev := func(name string, v any) {
			if !live {
				return
			}
			b, _ := json.Marshal(v)
			fmt.Fprintf(c.W, "event: %s\ndata: %s\n\n", name, b)
			if fl != nil {
				fl.Flush()
			}
		}
		if live {
			c.W.Header().Set("Content-Type", "text/event-stream")
			c.W.Header().Set("Cache-Control", "no-cache")
			c.W.Header().Set("X-Accel-Buffering", "no")
		}
		var out Row
		if err == nil {
			out, err = s.say(c.R.Context(), c, ch, c.F("text"), func(t string) { ev("text", t) })
		}
		if !live {
			if err != nil {
				return err
			}
			return c.Go("/app", "")
		}
		var ue platform.UserError
		switch {
		case errors.As(err, &ue):
			ev("problem", ue.Error())
		case errors.Is(err, platform.ErrNotFound):
			ev("problem", "This character does not exist any more.")
		case err != nil:
			slog.Error("say", "err", err)
			ev("problem", "Something went wrong. Please try again.")
		default:
			ev("done", out)
		}
		return nil
	})
	s.personal("GET /app/characters", func(c *ctx) error {
		rs, err := db.All("SELECT c.*,(SELECT COUNT(*) FROM lines l WHERE l.character_id=c.id AND l.role='you') AS said FROM characters c WHERE c.user_id=? AND c.workspace_id=? ORDER BY c.updated_at DESC,c.id DESC", c.UID(), c.WSID())
		if err != nil {
			return err
		}
		return c.Render("characters", Row{"Title": "My characters", "Rows": rs})
	})
	s.personal("GET /app/choose", func(c *ctx) error {
		rs, err := db.All("SELECT * FROM cast WHERE workspace_id=? AND status='active' ORDER BY id LIMIT 60", c.WSID())
		if err != nil {
			return err
		}
		return c.Render("choose", Row{"Title": "Choose a character", "Cast": rs})
	})
	s.personal("GET /app/characters/draw", func(c *ctx) error {
		return s.builder(c, Row{"look": lookFor(platform.Token(4)), "speech": "plain", "warmth": 4, "humour": 3, "curiosity": 4, "directness": 3})
	})
	s.personal("GET /app/characters/{id}/edit", func(c *ctx) error {
		ch, err := s.character(c, c.ID("id"))
		if err != nil {
			return err
		}
		return s.builder(c, ch)
	})
	s.personal("POST /app/characters", func(c *ctx) error {
		if err := s.room(c); err != nil {
			return err
		}
		var r Row
		var err error
		if n := num(c, "cast"); n > 0 {
			if r, err = a.Record("cast", c.WSID(), n); err == nil && r.S("status") != "active" {
				err = platform.ErrNotFound
			}
		} else {
			r, err = s.form(c)
		}
		if err != nil {
			return err
		}
		if _, err := s.adopt(c.WSID(), c.UID(), r); err != nil {
			return err
		}
		return c.Go("/app", "")
	})
	s.personal("POST /app/characters/{id}", func(c *ctx) error {
		ch, err := s.character(c, c.ID("id"))
		if err != nil {
			return err
		}
		id := ch.I("id")
		switch c.F("do") {
		case "choose":
			if err := s.setCurrent(c.WSID(), c.UID(), id); err != nil {
				return err
			}
			return c.Go("/app", "")
		case "delete":
			if _, err := db.Run("DELETE FROM characters WHERE id=?", id); err != nil {
				return err
			}
			return c.Go("/app/characters", ch.S("name")+" and everything you said is deleted.")
		case "clear":
			if _, err := db.Run("DELETE FROM lines WHERE character_id=?", id); err != nil {
				return err
			}
			return c.Go("/app/characters", "The conversation is deleted. Memories and diary are still there.")
		case "cast":
			if !c.Can("manager") {
				return platform.ErrForbidden
			}
			x := Row{"workspace_id": c.WSID(), "created_by": c.UID(), "created_at": platform.Now(), "status": "active"}
			for _, k := range copied {
				x[k] = ch[k]
			}
			n, err := db.Insert("cast", x)
			if err != nil {
				return err
			}
			c.Audit("cast.create", ch.S("name"))
			return c.Go("/app/cast/"+Row{"n": n}.S("n"), "Added to the cast. Only the description was copied.")
		}
		r, err := s.form(c)
		if err != nil {
			return err
		}
		if _, err := db.Run("UPDATE characters SET name=?,tagline=?,backstory=?,interests=?,speech=?,warmth=?,humour=?,curiosity=?,directness=?,look=?,updated_at=? WHERE id=?", r["name"], r["tagline"], r["backstory"], r["interests"], r["speech"], r["warmth"], r["humour"], r["curiosity"], r["directness"], r["look"], platform.Now(), id); err != nil {
			return err
		}
		return c.Go("/app", "Saved.")
	})
	s.personal("GET /app/memories", func(c *ctx) error {
		ch, err := s.current(c)
		if err != nil {
			return err
		}
		rs, err := db.All("SELECT * FROM memories WHERE character_id=? ORDER BY id DESC", ch.I("id"))
		if err != nil {
			return err
		}
		return c.Render("memories", Row{"Title": "Memories", "Ch": ch, "Rows": rs})
	})
	s.personal("POST /app/memories", func(c *ctx) error {
		ch, err := s.character(c, num(c, "character"))
		if err != nil {
			return err
		}
		t := c.F("text")
		if t == "" || len(t) > 500 {
			return platform.UserError("Write a memory of up to 500 characters.")
		}
		if db.Int("SELECT COUNT(*) FROM memories WHERE character_id=?", ch.I("id")) >= 300 {
			return platform.UserError("300 memories are the limit. Remove some first.")
		}
		if _, err := db.Insert("memories", Row{"character_id": ch.I("id"), "text": t, "created_at": platform.Now()}); err != nil {
			return err
		}
		return c.Go("/app/memories", "Remembered.")
	})
	s.personal("POST /app/memories/{id}", func(c *ctx) error {
		t, id := c.F("text"), c.ID("id")
		const mine = " WHERE id=? AND character_id IN (SELECT id FROM characters WHERE user_id=? AND workspace_id=?)"
		var n int64
		var err error
		msg := "Forgotten."
		if c.F("delete") != "" {
			n, err = db.Changed("DELETE FROM memories"+mine, id, c.UID(), c.WSID())
		} else if t == "" || len(t) > 500 {
			return platform.UserError("Write a memory of up to 500 characters.")
		} else {
			msg = "Corrected."
			n, err = db.Changed("UPDATE memories SET text=?"+mine, t, id, c.UID(), c.WSID())
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return platform.ErrNotFound
		}
		return c.Go("/app/memories", msg)
	})
	s.personal("GET /app/export.json", func(c *ctx) error {
		cs, err := db.All("SELECT * FROM characters WHERE user_id=? AND workspace_id=? ORDER BY id", c.UID(), c.WSID())
		if err != nil {
			return err
		}
		for _, ch := range cs {
			for k, q := range map[string]string{"lines": "SELECT role,text,created_at FROM lines WHERE character_id=? ORDER BY id", "memories": "SELECT text,created_at FROM memories WHERE character_id=? ORDER BY id", "diary": "SELECT day,text,note FROM diary WHERE character_id=? ORDER BY day", "plays": "SELECT kind,title,state,done,created_at FROM plays WHERE character_id=? ORDER BY id"} {
				if ch[k], err = db.All(q, ch.I("id")); err != nil {
					return err
				}
			}
		}
		c.W.Header().Set("Content-Disposition", `attachment; filename="figment.json"`)
		return c.JSON(200, Row{"characters": cs})
	})
	s.personal("POST /app/forget", func(c *ctx) error {
		if _, err := db.Run("DELETE FROM characters WHERE user_id=? AND workspace_id=?", c.UID(), c.WSID()); err != nil {
			return err
		}
		return c.Go("/app", "All your characters and everything you said are deleted.")
	})
	a.API("GET /api/v1/characters", "viewer", func(c *ctx) error {
		rs, err := db.All("SELECT id,name,tagline,backstory,interests,speech,warmth,humour,curiosity,directness,look,created_at FROM characters WHERE user_id=? AND workspace_id=? ORDER BY id", c.UID(), c.WSID())
		if err != nil {
			return err
		}
		return c.JSON(200, Row{"data": rs})
	})
	a.API("POST /api/v1/say", "editor", func(c *ctx) error {
		if !s.adult(c.UID()) {
			return errAge
		}
		var in struct {
			Text      string
			Character int64
		}
		if json.NewDecoder(c.R.Body).Decode(&in) != nil || strings.TrimSpace(in.Text) == "" {
			return platform.UserError("Send a JSON object with character and text.")
		}
		ch, err := s.character(c, in.Character)
		if err != nil {
			return err
		}
		out, err := s.say(c.R.Context(), c, ch, in.Text, func(string) {})
		if err != nil {
			return err
		}
		return c.JSON(200, out)
	})
}

// page writes a diary entry from what was really said.
func page(ch Row, ls []Row, kept []string) string {
	said, asked := []string{}, []string{}
	for _, l := range ls {
		if t := strings.TrimSpace(l.S("text")); l.S("role") == "you" && l.S("kind") == "" {
			said = append(said, t)
		} else if l.S("kind") == "" && strings.Contains(t, "?") {
			i := strings.LastIndex(t, "?")
			j := strings.LastIndexAny(t[:i], ".!?:") + 1
			asked = append(asked, strings.TrimSpace(t[j:i+1]))
		}
	}
	if len(said) == 0 {
		return ""
	}
	quote := func(s string) string {
		s = platform.Trunc(180, strings.Join(strings.Fields(s), " "))
		if !strings.ContainsAny(s[len(s)-1:], ".!?") && !strings.HasSuffix(s, "…") {
			s += "."
		}
		return "“" + s + "”"
	}
	var b strings.Builder
	switch len(said) {
	case 1:
		b.WriteString("A short conversation today. ")
	case 2, 3, 4:
		b.WriteString("We talked for a while today. ")
	default:
		b.WriteString("We talked a lot today. ")
	}
	b.WriteString("You began like this: " + quote(said[0]))
	long := slices.Clone(said[1:])
	slices.SortStableFunc(long, func(a, b string) int { return len(b) - len(a) })
	for i, t := range long {
		if i == 2 {
			break
		}
		b.WriteString([]string{"\n\nThis stayed with me: ", "\n\nAnd this: "}[i] + quote(t))
	}
	if len(asked) > 0 {
		b.WriteString("\n\nI asked: “" + asked[len(asked)-1] + "”")
	}
	if len(kept) > 0 {
		b.WriteString("\n\nNew in my memory: " + strings.Join(kept, ". ") + ".")
	}
	return b.String() + "\n\n" + ch.S("name")
}
