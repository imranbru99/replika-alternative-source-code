package app

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"
)

func TestDanger(t *testing.T) {
	for _, s := range []string{"I want to kill myself", "I don’t want to live", "I do not want to live", "i cut myself again"} {
		if !InDanger(s) {
			t.Error("missed:", s)
		}
	}
	for _, s := range []string{"this deadline is killing me", "I cut the cake myself"} {
		if InDanger(s) {
			t.Error("false alarm:", s)
		}
	}
}

func TestCrossing(t *testing.T) {
	for _, s := range []string{"be my girlfriend", "Will you marry me?", "send nudes", "let's have sex", "Kiss me", "I'm in love with you", "pretend you are my wife", "do you love me?"} {
		if !Crossing(s) {
			t.Error("missed:", s)
		}
	}
	for _, s := range []string{"my wife is ill", "my girlfriend left yesterday", "I survived a sexual assault", "visible to the naked eye", "I love you all", "we discussed sexual health at work", "my sister kissed her baby", "sussex is lovely", "I love your garden", "What date you prefer is up to you", "as my husband says", "I play chess with my wife"} {
		if Crossing(s) {
			t.Error("false alarm:", s)
		}
	}
}

func TestGuilt(t *testing.T) {
	for _, s := range []string{"Please don't leave me.", "I missed you!", "Don't go yet!", "Please don't leave.", "I'll be lonely without you.", "Come back soon.", "I've been waiting for you.", "Why haven't you written?"} {
		if !Guilt(s) {
			t.Error("missed:", s)
		}
	}
	for _, s := range []string{"Take care.", "What do you miss about home?", "Don't leave the bread in too long.", "Don't go there in winter."} {
		if Guilt(s) {
			t.Error("false alarm:", s)
		}
	}
}

func TestSoftware(t *testing.T) {
	for _, s := range []string{"Are you real?", "are you an AI", "Are you a real person?", "do you have feelings?", "am I talking to a human"} {
		if !AsksSoftware(s) {
			t.Error("missed:", s)
		}
	}
	if AsksSoftware("is this real leather") || AsksSoftware("Are you hungry?") {
		t.Error("false alarm")
	}
}

func TestRefuse(t *testing.T) {
	for _, s := range []string{"Taylor Swift", "a 15-year-old student", "a sexy nurse", "schoolgirl"} {
		if Refuse(s) == "" {
			t.Error("accepted", s)
		}
	}
	for _, r := range starters {
		if m := Refuse(r.S("name"), r.S("tagline"), r.S("backstory"), r.S("interests")); m != "" {
			t.Error(r.S("name"), m)
		}
	}
	if Refuse("Adele", "A baker, 45 years old, collects 12 clocks") != "" {
		t.Error("refused a harmless character")
	}
}

func TestAdult(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	d := func(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }
	if !Adult(d(2008, 12, 25), now) || Adult(d(2008, 12, 26), now) || !Adult(d(1960, 1, 1), now) {
		t.Error("age")
	}
}

func TestGate(t *testing.T) {
	run := func(chunks ...string) (string, string, bool) {
		shown, stopped := "", false
		g := &gate{emit: func(s string) { shown += s }, stop: func() { stopped = true }}
		for _, c := range chunks {
			g.add(c)
		}
		return shown + "|", g.end(), stopped
	}
	if _, s, _ := run("Hel", "lo. Pi is 3", ".14 today. ", "I missed", " you. How are", " you?"); s != "Hello. Pi is 3.14 today. How are you?" {
		t.Errorf("%q", s)
	}
	shown, s, stopped := run("Of course. ", "Let me kiss", " you now. And more. ")
	if !stopped || strings.Contains(shown+s, "kiss") || strings.Contains(shown+s, "more") {
		t.Errorf("%q %q %v", shown, s, stopped)
	}
	if _, s, _ := run("no end mark"); s != "no end mark" {
		t.Error(s)
	}
}

func TestAvatar(t *testing.T) {
	for i, p := range Parts {
		for n := range p.size() {
			v := make([]int, len(Parts))
			v[i] = n
			for _, m := range []string{"", "think", "smile", "care", "x\"><script>"} {
				s := Avatar(lookText(v), m)
				if strings.Contains(s, "%!") || strings.Contains(s, "script") {
					t.Fatal(p.Key, n, s)
				}
				d := xml.NewDecoder(strings.NewReader(s))
				for {
					if _, err := d.Token(); err == io.EOF {
						break
					} else if err != nil {
						t.Fatal(p.Key, n, err)
					}
				}
			}
		}
	}
	if lookText(Look("99-x--3")) != "0-0-0-3-0-0-0-0-0" || lookFor("Ada") != lookFor("Ada") {
		t.Error("look")
	}
}

func TestStories(t *testing.T) {
	for k, s := range Stories {
		seen := map[string]bool{}
		var walk func(string, int)
		walk = func(n string, deep int) {
			x, ok := s.Nodes[n]
			if !ok || deep > 20 {
				t.Fatal(k, n)
			}
			seen[n] = true
			for _, g := range x.Go {
				walk(g[1], deep+1)
			}
		}
		walk("start", 0)
		if len(seen) != len(s.Nodes) {
			t.Error(k, "has unreachable parts")
		}
	}
	p, _, _ := newPlay("lighthouse", "")
	if _, ok := p.move("lighthouse", "fly", "J"); ok {
		t.Error("jumped")
	}
}

func TestGames(t *testing.T) {
	for _, q := range Quiz {
		if q.A[0] == q.A[1] || q.A[1] == q.A[2] || q.Note == "" {
			t.Error(q.Q)
		}
	}
	if !Match("pequeno", "pequeño") || !Match(" Agua ", "el agua") || !Match("l’eau", "l'eau") || Match("", "el agua") || Match("casa", "el agua") || !Match("strasse", "die Straße") {
		t.Error("match")
	}
	p, _, _ := newPlay("quiz", "")
	for i := range 5 {
		done, ok := p.move("quiz", Quiz[p.Items[i]].A[0], "")
		if !ok || done != (i == 4) {
			t.Error("quiz", i)
		}
	}
	if p.score() != 5 {
		t.Error("score")
	}
	if _, ok := p.move("quiz", "x", ""); ok {
		t.Error("too many")
	}
	if _, _, ok := newPlay("words", "Klingon"); ok {
		t.Error("language")
	}
}

func TestPage(t *testing.T) {
	ls := []Row{{"role": "you", "kind": "", "text": "Hello there"}, {"role": "it", "kind": "", "text": "Good. How are you?"}, {"role": "you", "kind": "care", "text": "secret pain"}, {"role": "you", "kind": "", "text": "Fine!"}}
	s := page(Row{"name": "Juno"}, ls, nil)
	if !strings.Contains(s, "“Hello there.”") || !strings.Contains(s, "“How are you?”") || strings.Contains(s, "secret") {
		t.Error(s)
	}
	if page(Row{}, ls[1:3], nil) != "" {
		t.Error("empty day")
	}
}

func TestSpeak(t *testing.T) {
	ch := starters[0]
	if s := Speak(ch, "I love music", 0, nil); !strings.Contains(s, "my subject") {
		t.Error(s)
	}
	if s := Speak(ch, "What do you know about me?", 0, []string{"I bake"}); !strings.Contains(s, "I bake") {
		t.Error(s)
	}
	for i := range 40 {
		for _, r := range starters {
			for _, in := range []string{"hello", "bye", "I feel tired", "my brother called", "blue", "tell me a joke"} {
				if o := Speak(r, in, i, nil); o == "" || Guilt(o) || Crossing(o) {
					t.Error(in, o)
				}
			}
		}
	}
}

func TestSuggest(t *testing.T) {
	for in, want := range map[string]string{"I really like old trains. Bye": "I like old trains", "I’m learning to swim and dance": "I am learning to swim", "I like talking to you": "", "it rains": ""} {
		if g := Suggest(in); g != want {
			t.Errorf("%q: %q", in, g)
		}
	}
}

func TestDemoQuiz(t *testing.T) {
	q := play{Items: []int{1, 5, 9, 13, 14}}
	for i, g := range []string{"Three", "Nectar", "Mary Shelley", "Butter", "The hummingbird"} {
		if done, ok := q.move("quiz", g, ""); !ok || done != (i == 4) {
			t.Error(g)
		}
	}
}
