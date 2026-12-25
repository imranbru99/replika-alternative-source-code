package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/imranbru99/replika-alternative-source-code/internal/agent"
	"github.com/imranbru99/replika-alternative-source-code/internal/platform"
)

// dayLines returns the conversation of one day in a time zone.
func (s *service) dayLines(ch int64, day string, z *time.Location) ([]Row, error) {
	t, err := time.ParseInLocation("2006-01-02", day, z)
	if err != nil {
		return nil, platform.UserError("Choose a day.")
	}
	return s.a.DB.All("SELECT * FROM lines WHERE character_id=? AND created_at>=? AND created_at<? ORDER BY id", ch, t.Unix(), t.AddDate(0, 0, 1).Unix())
}

func (s *service) savePlay(ch int64, kind, title string, p play, step int, done bool, at int64) error {
	b, _ := json.Marshal(p)
	d := 0
	if done {
		d = 1
	}
	_, err := s.a.DB.Insert("plays", Row{"character_id": ch, "kind": kind, "title": title, "state": string(b), "step": step, "done": d, "created_at": at})
	return err
}

func (s *service) play(c *ctx, id int64) (Row, Row, play, error) {
	var p play
	r, err := s.a.DB.One("SELECT p.* FROM plays p JOIN characters c ON c.id=p.character_id WHERE p.id=? AND c.user_id=? AND c.workspace_id=?", id, c.UID(), c.WSID())
	if err != nil {
		return nil, nil, p, err
	}
	if r == nil {
		return nil, nil, p, platform.ErrNotFound
	}
	if err := json.Unmarshal([]byte(r.S("state")), &p); err != nil {
		return nil, nil, p, err
	}
	ch, err := s.character(c, r.I("character_id"))
	return r, ch, p, err
}

// writeDiary makes the page of a day, with the connected model if there is one.
func (s *service) writeDiary(x context.Context, c *ctx, ch Row, day string) (string, string, error) {
	z := s.zone(c.UID())
	ls, err := s.dayLines(ch.I("id"), day, z)
	if err != nil {
		return "", "", err
	}
	t, _ := time.ParseInLocation("2006-01-02", day, z)
	kept := []string{}
	ms, _ := s.a.DB.All("SELECT text FROM memories WHERE character_id=? AND created_at>=? AND created_at<? ORDER BY id LIMIT 5", ch.I("id"), t.Unix(), t.AddDate(0, 0, 1).Unix())
	for _, m := range ms {
		kept = append(kept, strings.TrimRight(m.S("text"), "."))
	}
	plain := page(ch, ls, kept)
	if plain == "" {
		return "", "", platform.UserError("You did not talk on this day.")
	}
	m := s.model(c.WS)
	if !m.Ready() || s.a.CheckQuota(c.WSID(), "messages") != nil {
		return plain, "built-in", nil
	}
	s.a.Meter(c.WSID(), "messages", 1)
	var b strings.Builder
	for _, l := range ls {
		if l.S("kind") == "" {
			b.WriteString(map[string]string{"you": "User: ", "it": ch.S("name") + ": "}[l.S("role")] + platform.Trunc(600, l.S("text")) + "\n")
		}
	}
	text := b.String()
	if len(text) > 12000 {
		text = strings.ToValidUTF8(text[len(text)-12000:], "")
	}
	out, _, err := m.Chat(x, []agent.Message{{Role: "system", Content: manners + "\nWrite the diary page of " + ch.S("name") + " (" + ch.S("tagline") + "; " + temper(ch) + ") about the conversation below. First person, 60 to 120 words, plain text, addressed to the user as “you”. Use only what was really said. Invent no events, no feelings of longing and no plans. " + speech[ch.S("speech")]}, {Role: "user", Content: text}}, nil)
	if err != nil {
		slog.Warn("diary", "err", err)
		return plain, "built-in", nil
	}
	g := &gate{emit: func(string) {}, stop: func() {}}
	g.add(out.Content)
	if t := g.end(); !g.crossed && t != "" {
		return t, m.Name, nil
	}
	return plain, "built-in", nil
}

func (s *service) playRoutes() {
	db, num := s.a.DB, func(c *ctx, k string) int64 { return Row{"n": c.F(k)}.I("n") }
	date := func(d string) string { t, _ := time.Parse("2006-01-02", d); return t.Format("Monday, 2 January") }
	s.personal("GET /app/diary", func(c *ctx) error {
		ch, err := s.current(c)
		if err != nil {
			return err
		}
		id, z := ch.I("id"), s.zone(c.UID())
		rs, err := db.All("SELECT * FROM diary WHERE character_id=? ORDER BY day DESC LIMIT 200", id)
		if err != nil {
			return err
		}
		have := map[string]bool{}
		for _, r := range rs {
			have[r.S("day")] = true
			r["label"] = date(r.S("day"))
		}
		days, seen := []Row{}, map[string]bool{}
		ls, err := db.All("SELECT created_at FROM lines WHERE character_id=? AND role='you' AND kind='' ORDER BY id DESC LIMIT 2000", id)
		if err != nil {
			return err
		}
		for _, l := range ls {
			d := time.Unix(l.I("created_at"), 0).In(z).Format("2006-01-02")
			if !seen[d] && !have[d] && len(days) < 14 {
				days = append(days, Row{"day": d, "label": date(d)})
			}
			seen[d] = true
		}
		// what happened together, without counting gaps
		first, _ := db.One("SELECT MIN(created_at) AS at FROM lines WHERE character_id=? AND role='you'", id)
		ps, _ := db.All("SELECT id,title,created_at FROM plays WHERE character_id=? AND done=1 ORDER BY id DESC LIMIT 12", id)
		return c.Render("diary", Row{"Title": "Diary", "Ch": ch, "Rows": rs, "Days": days, "First": first, "Plays": ps})
	})
	s.personal("POST /app/diary", func(c *ctx) error {
		ch, err := s.character(c, num(c, "character"))
		if err != nil {
			return err
		}
		day := c.F("day")
		if db.Int("SELECT COUNT(*) FROM diary WHERE character_id=? AND day=?", ch.I("id"), day) > 0 {
			return platform.UserError("This day already has a page. Delete it to get a new one.")
		}
		text, engine, err := s.writeDiary(c.R.Context(), c, ch, day)
		if err != nil {
			return err
		}
		if _, err := db.Exec("INSERT INTO diary(character_id,day,text,engine,created_at) VALUES(?,?,?,?,?) ON CONFLICT(character_id,day) DO NOTHING", ch.I("id"), day, text, engine, platform.Now()); err != nil {
			return err
		}
		return c.Go("/app/diary", "")
	})
	s.personal("POST /app/diary/{id}", func(c *ctx) error {
		const mine = " WHERE id=? AND character_id IN (SELECT id FROM characters WHERE user_id=? AND workspace_id=?)"
		var n int64
		var err error
		if c.F("delete") != "" {
			n, err = db.Changed("DELETE FROM diary"+mine, c.ID("id"), c.UID(), c.WSID())
		} else {
			n, err = db.Changed("UPDATE diary SET note=?"+mine, platform.Trunc(2000, c.F("note")), c.ID("id"), c.UID(), c.WSID())
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return platform.ErrNotFound
		}
		return c.Go("/app/diary", "Saved.")
	})
	s.personal("GET /app/play", func(c *ctx) error {
		ch, err := s.current(c)
		if err != nil {
			return err
		}
		rs, err := db.All("SELECT * FROM plays WHERE character_id=? ORDER BY id DESC LIMIT 20", ch.I("id"))
		if err != nil {
			return err
		}
		return c.Render("play", Row{"Title": "Play", "Ch": ch, "Rows": rs, "Stories": Stories, "Langs": []string{"Spanish", "French", "German", "Italian"}})
	})
	s.personal("POST /app/play", func(c *ctx) error {
		ch, err := s.character(c, num(c, "character"))
		if err != nil {
			return err
		}
		p, title, ok := newPlay(c.F("kind"), c.F("lang"))
		if !ok {
			return platform.UserError("Choose something to play.")
		}
		if err := s.savePlay(ch.I("id"), c.F("kind"), title, p, 0, false, platform.Now()); err != nil {
			return err
		}
		id := db.Int("SELECT MAX(id) FROM plays WHERE character_id=?", ch.I("id"))
		return c.Go("/app/play/"+Row{"n": id}.S("n"), "")
	})
	s.personal("GET /app/play/{id}", func(c *ctx) error {
		r, ch, p, err := s.play(c, c.ID("id"))
		if err != nil {
			return err
		}
		d, done := Row{"Title": r.S("title"), "R": r, "Ch": ch, "Mood": ""}, r.I("done") == 1
		at := len(p.Given)
		switch r.S("kind") {
		case "quiz":
			rs := []Row{}
			for i, g := range p.Given {
				q := Quiz[p.Items[i]]
				rs = append(rs, Row{"q": q.Q, "given": g, "right": q.A[0], "ok": map[bool]string{true: "1"}[p.Right[i]], "note": q.Note})
			}
			d["Past"], d["Of"], d["At"], d["Score"] = rs, len(p.Items), at, p.score()
			if !done {
				q := Quiz[p.Items[at]]
				o := order(p.Items[at])
				d["Ask"], d["Options"] = q.Q, []string{q.A[o[0]], q.A[o[1]], q.A[o[2]]}
			}
		case "words":
			rs := []Row{}
			for i, g := range p.Given {
				w := Words[p.Lang][p.Items[i]]
				rs = append(rs, Row{"q": w[0], "given": g, "right": w[1], "ok": map[bool]string{true: "1"}[p.Right[i]]})
			}
			d["Past"], d["Of"], d["At"], d["Score"], d["Lang"] = rs, len(p.Items), at, p.score(), p.Lang
			if !done {
				d["Ask"], d["Type"] = Words[p.Lang][p.Items[at]][0], true
			}
		case "know":
			d["Of"], d["At"] = len(Pairs), at
			rs, kept := []Row{}, s.memories(ch.I("id"))
			for i, g := range p.Given {
				t := Pairs[i][3]
				if g == "2" {
					t = Pairs[i][4]
				}
				x := Row{"text": t, "kept": ""}
				if slices.Contains(kept, t) {
					x["kept"] = "1"
				}
				rs = append(rs, x)
			}
			d["Learned"] = rs
			if !done {
				d["Ask"], d["Pair"] = Pairs[at][0], []string{Pairs[at][1], Pairs[at][2]}
			}
		default:
			st := Stories[r.S("kind")]
			n := st.Nodes[p.Node]
			d["Story"], d["Told"], d["Text"], d["Go"] = true, p.Path, strings.ReplaceAll(n.Text, "{name}", ch.S("name")), n.Go
		}
		if at > 0 && len(p.Right) == at {
			d["Mood"] = map[bool]string{true: "smile", false: "think"}[p.Right[at-1]]
		}
		if done {
			d["Mood"] = "smile"
		}
		return c.Render("round", d)
	})
	s.personal("POST /app/play/{id}", func(c *ctx) error {
		r, ch, p, err := s.play(c, c.ID("id"))
		if err != nil {
			return err
		}
		to := "/app/play/" + r.S("id")
		if c.F("delete") != "" {
			if _, err := db.Run("DELETE FROM plays WHERE id=?", r.I("id")); err != nil {
				return err
			}
			return c.Go("/app/play", "Deleted.")
		}
		if c.F("keep") != "" { // remember what was learned
			if r.S("kind") != "know" || r.I("done") == 0 {
				return platform.UserError("There is nothing to remember here.")
			}
			for i, g := range p.Given {
				t := Pairs[i][3]
				if g == "2" {
					t = Pairs[i][4]
				}
				if c.F("m"+Row{"n": i}.S("n")) != "" && !slices.Contains(s.memories(ch.I("id")), t) {
					if _, err := db.Insert("memories", Row{"character_id": ch.I("id"), "text": t, "created_at": platform.Now()}); err != nil {
						return err
					}
				}
			}
			return c.Go("/app/memories", "Remembered.")
		}
		if r.I("done") == 1 || num(c, "step") != r.I("step") { // an old page or a double click
			return c.Go(to, "")
		}
		done, ok := p.move(r.S("kind"), c.F("answer"), ch.S("name"))
		if !ok {
			return platform.UserError("Choose one of the answers.")
		}
		b, _ := json.Marshal(p)
		d := 0
		if done {
			d = 1
		}
		if _, err := db.Changed("UPDATE plays SET state=?,step=step+1,done=? WHERE id=? AND step=?", string(b), d, r.I("id"), r.I("step")); err != nil {
			return err
		}
		return c.Go(to, "")
	})
}
