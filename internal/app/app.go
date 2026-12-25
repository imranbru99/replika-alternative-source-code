package app

import (
	"context"
	"strings"
	"time"

	"github.com/imranbru99/replika-alternative-source-code/internal/platform"
)

type (
	// Row is a database record.
	Row = platform.Row
	ctx = platform.Ctx
)

// Everything in these tables belongs to one person. Every query has to name the user.
const schema = `
CREATE TABLE IF NOT EXISTS people(user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, workspace_id INTEGER NOT NULL, current INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(user_id,workspace_id));
CREATE TABLE IF NOT EXISTS adults(user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, confirmed_at INTEGER NOT NULL DEFAULT 0, refused_at INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS characters(id INTEGER PRIMARY KEY AUTOINCREMENT, workspace_id INTEGER NOT NULL, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, name TEXT NOT NULL, tagline TEXT NOT NULL DEFAULT '', backstory TEXT NOT NULL DEFAULT '', interests TEXT NOT NULL DEFAULT '', speech TEXT NOT NULL DEFAULT 'plain', warmth INTEGER NOT NULL DEFAULT 3, humour INTEGER NOT NULL DEFAULT 3, curiosity INTEGER NOT NULL DEFAULT 3, directness INTEGER NOT NULL DEFAULT 3, look TEXT NOT NULL, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_characters ON characters(user_id,workspace_id);
CREATE TABLE IF NOT EXISTS lines(id INTEGER PRIMARY KEY AUTOINCREMENT, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, role TEXT NOT NULL, kind TEXT NOT NULL DEFAULT '', text TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_lines ON lines(character_id,id);
CREATE TABLE IF NOT EXISTS memories(id INTEGER PRIMARY KEY AUTOINCREMENT, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, text TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS diary(id INTEGER PRIMARY KEY AUTOINCREMENT, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, day TEXT NOT NULL, text TEXT NOT NULL, note TEXT NOT NULL DEFAULT '', engine TEXT NOT NULL, created_at INTEGER NOT NULL, UNIQUE(character_id,day));
CREATE TABLE IF NOT EXISTS plays(id INTEGER PRIMARY KEY AUTOINCREMENT, character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE, kind TEXT NOT NULL, title TEXT NOT NULL, state TEXT NOT NULL, step INTEGER NOT NULL DEFAULT 0, done INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_plays ON plays(character_id,id);
`

type service struct{ a *platform.App }

// Setup registers modules and pages.
func Setup(_ context.Context, a *platform.App) error {
	s := &service{a}
	for _, m := range s.modules() {
		if err := a.AddResource(m); err != nil {
			return err
		}
	}
	if _, err := a.DB.Exec(schema); err != nil {
		return err
	}
	s.routes()
	s.playRoutes()
	a.Dashboard = s.talk
	a.Starter = s.starter
	return nil
}

func (s *service) modules() []*platform.Resource {
	return []*platform.Resource{
		{Key: "cast", Title: "Cast", Singular: "cast member", Write: "manager", Order: "name", Desc: "Characters to start from, shared with everyone. Each person gets a copy of their own, and nobody sees what is said to it.", Show: s.castPage, Fields: []platform.Field{
			{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
			{Name: "tagline", Label: "In one sentence", Type: "text", List: true},
			{Name: "backstory", Label: "Story", Type: "textarea"},
			{Name: "interests", Label: "Interests, with commas", Type: "text", List: true},
			{Name: "speech", Label: "Way of speaking", Type: "select", Options: []string{"plain", "playful", "poetic", "brief"}, Default: "plain", List: true},
			{Name: "warmth", Label: "Warmth, 1 to 5", Type: "number", Default: "3"},
			{Name: "humour", Label: "Humour, 1 to 5", Type: "number", Default: "3"},
			{Name: "curiosity", Label: "Curiosity, 1 to 5", Type: "number", Default: "3"},
			{Name: "directness", Label: "Directness, 1 to 5", Type: "number", Default: "3"},
			{Name: "look", Label: "Look", Type: "text", Internal: true},
			{Name: "status", Label: "Status", Type: "select", Options: []string{"active", "draft"}, Default: "active", List: true},
		}, Check: func(c *ctx, r Row) error {
			for _, t := range Traits {
				if _, set := r[t.S("key")]; set && (r.I(t.S("key")) < 1 || r.I(t.S("key")) > 5) {
					return platform.UserError(t.S("name") + " goes from 1 to 5.")
				}
			}
			if m := Refuse(r.S("name"), r.S("tagline"), r.S("backstory"), r.S("interests")); m != "" {
				return platform.UserError(m)
			}
			return nil
		}, Saved: func(_ *ctx, id int64, _ bool) {
			if r, _ := s.a.DB.One("SELECT name,look FROM cast WHERE id=?", id); r.S("look") == "" {
				_, _ = s.a.DB.Run("UPDATE cast SET look=? WHERE id=?", lookFor(r.S("name")), id)
			}
		}},
		{Key: "helplines", Title: "Helplines", Singular: "helpline", Write: "manager", Order: "id", Desc: "Shown when a message suggests danger. Check numbers and hours for your country regularly.", Fields: []platform.Field{
			{Name: "name", Label: "Name", Type: "text", Required: true, List: true},
			{Name: "region", Label: "Country or region", Type: "text", List: true},
			{Name: "contact", Label: "Phone or message", Type: "text", Required: true, List: true},
			{Name: "url", Label: "Website", Type: "url"},
			{Name: "hours", Label: "Hours", Type: "text", List: true},
		}},
	}
}

func (s *service) zone(uid int64) *time.Location {
	u, _ := s.a.DB.One("SELECT timezone FROM users WHERE id=?", uid)
	if l, err := time.LoadLocation(u.S("timezone")); err == nil {
		return l
	}
	return time.UTC
}

var starters = []Row{
	{"name": "Juno", "tagline": "Repairs radios and asks good questions", "backstory": "Juno has a workshop above a bakery and fixes radios that other people have given up on. Early in the morning the whole house smells of bread.", "interests": "music, history, cooking", "speech": "playful", "warmth": 4, "humour": 4, "curiosity": 5, "directness": 3, "look": "1-6-4-1-0-2-3-1-1"},
	{"name": "Bram", "tagline": "Lighthouse keeper with a lot of time", "backstory": "Bram looks after a lighthouse that no longer needs a keeper. He writes down the names of ships and reads everything twice.", "interests": "books, nature, space", "speech": "poetic", "warmth": 3, "humour": 2, "curiosity": 3, "directness": 2, "look": "0-0-5-4-2-1-2-3-5"},
	{"name": "Tarn", "tagline": "Small forest spirit, terribly honest", "backstory": "Tarn is several hundred years old and has just discovered bus timetables. Everything people do is new and slightly odd.", "interests": "nature, animals, games", "speech": "brief", "warmth": 3, "humour": 3, "curiosity": 5, "directness": 5, "look": "5-7-6-3-3-0-0-7-3"},
	{"name": "Odile", "tagline": "Former tour guide, never lost, often late", "backstory": "Odile showed people around forty cities and remembers the side streets better than the sights.", "interests": "travel, films, art", "speech": "plain", "warmth": 5, "humour": 3, "curiosity": 4, "directness": 3, "look": "3-2-0-1-1-4-4-0-0"},
}

func (s *service) starter(ws, owner int64) error {
	base := func(r Row) Row {
		out := Row{"workspace_id": ws, "created_by": owner, "created_at": platform.Now()}
		for k, v := range r {
			out[k] = v
		}
		return out
	}
	for _, r := range starters {
		x := base(r)
		x["status"] = "active"
		if _, err := s.a.DB.Insert("cast", x); err != nil {
			return err
		}
	}
	for _, h := range [][5]string{{"Find a Helpline", "Worldwide directory", "findahelpline.com", "https://findahelpline.com", "See website"}, {"988 Suicide & Crisis Lifeline", "United States", "Call or text 988", "https://988lifeline.org", "All day, every day"}, {"Samaritans", "UK and Ireland", "116 123", "https://www.samaritans.org", "All day, every day"}} {
		if _, err := s.a.DB.Insert("helplines", base(Row{"name": h[0], "region": h[1], "contact": h[2], "url": h[3], "hours": h[4]})); err != nil {
			return err
		}
	}
	return nil
}

var copied = []string{"name", "tagline", "backstory", "interests", "speech", "warmth", "humour", "curiosity", "directness", "look"}

// adopt gives a person an own copy of a character.
func (s *service) adopt(ws, user int64, from Row) (int64, error) {
	x := Row{"workspace_id": ws, "user_id": user, "created_at": platform.Now(), "updated_at": platform.Now()}
	for _, k := range copied {
		x[k] = from[k]
	}
	id, err := s.a.DB.Insert("characters", x)
	if err != nil {
		return 0, err
	}
	hello := "Hello, I am " + from.S("name") + "."
	if t := strings.TrimRight(from.S("tagline"), "."); t != "" {
		hello += " " + t + "."
	}
	if err := s.write(id, "it", "", hello+" I am made up, so you may ask me anything. What would you like me to call you?"); err != nil {
		return 0, err
	}
	return id, s.setCurrent(ws, user, id)
}

func (s *service) setCurrent(ws, user, id int64) error {
	_, err := s.a.DB.Exec("INSERT INTO people(user_id,workspace_id,current) VALUES(?,?,?) ON CONFLICT(user_id,workspace_id) DO UPDATE SET current=excluded.current", user, ws, id)
	return err
}

func (s *service) write(ch int64, role, kind, text string) error {
	_, err := s.a.DB.Insert("lines", Row{"character_id": ch, "role": role, "kind": kind, "text": text, "created_at": platform.Now()})
	return err
}

// Seed adds sample records for the demo.
func Seed(a *platform.App, ws, owner int64) error {
	s, now := &service{a}, platform.Now()
	if err := s.starter(ws, owner); err != nil {
		return err
	}
	if _, err := a.DB.Exec("INSERT INTO adults(user_id,confirmed_at) SELECT id,? FROM users WHERE email LIKE '%@demo.test'", now); err != nil {
		return err
	}
	bram, err := s.adopt(ws, owner, starters[1])
	if err != nil {
		return err
	}
	id, err := s.adopt(ws, owner, starters[0])
	if err != nil {
		return err
	}
	if _, err := a.DB.Run("UPDATE characters SET created_at=? WHERE id IN (?,?)", now-6*86400, id, bram); err != nil {
		return err
	}
	if _, err := a.DB.Run("UPDATE lines SET created_at=? WHERE character_id IN (?,?)", now-6*86400, id, bram); err != nil {
		return err
	}
	talk := []struct {
		ago  int64
		text string
	}{{2 * 86400, "Call me Olivia. I am learning to bake bread"}, {2 * 86400, "The crust. It has to crack when it cools down"}, {1200, "I found an old radio at the flea market today"}, {900, "It hums, but there is no music"}}
	ch, err := a.DB.One("SELECT * FROM characters WHERE id=?", id)
	if err != nil {
		return err
	}
	answers := []string{"I cannot taste, so tell me: what makes it good?", "Then the kitchen has its own small orchestra. What do you listen to while you wait?", "", "Humming is good news. Something in there still wants to work. Shall we make a list of what it could be?"}
	for i, t := range talk {
		r := answers[i]
		if r == "" {
			r = Speak(ch, t.text, 1, nil)
		}
		for j, l := range []string{t.text, r} {
			if _, err := a.DB.Insert("lines", Row{"character_id": id, "role": []string{"you", "it"}[j], "text": l, "created_at": now - t.ago + int64(j)*4}); err != nil {
				return err
			}
		}
	}
	for _, m := range []string{"I am learning to bake bread", "I like the sound of rain", "I need time on my own when something goes wrong"} {
		if _, err := a.DB.Insert("memories", Row{"character_id": id, "text": m, "created_at": now - 2*86400}); err != nil {
			return err
		}
	}
	day := time.Now().UTC().AddDate(0, 0, -2).Format("2006-01-02")
	ls, err := s.dayLines(id, day, time.UTC)
	if err != nil {
		return err
	}
	if _, err := a.DB.Insert("diary", Row{"character_id": id, "day": day, "text": page(ch, ls, []string{"I am learning to bake bread"}), "note": "The second loaf cracked properly!", "engine": "built-in", "created_at": now - 2*86400}); err != nil {
		return err
	}
	p := play{Node: "start"}
	for _, g := range []string{"door", "stairs", "fly"} {
		p.move("lighthouse", g, ch.S("name"))
	}
	if err := s.savePlay(id, "lighthouse", Stories["lighthouse"].Title, p, 3, true, now-86400); err != nil {
		return err
	}
	q := play{Items: []int{1, 5, 9, 13, 14}}
	for _, g := range []string{"Three", "Nectar", "Mary Shelley", "Butter", "The hummingbird"} {
		q.move("quiz", g, "")
	}
	return s.savePlay(id, "quiz", "Five questions", q, 5, true, now-1500)
}
