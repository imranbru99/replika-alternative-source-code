package app

import (
	"regexp"
	"strings"
)

type topic struct {
	words *regexp.Regexp
	name  string
	say   []string
}

// topics give characters something of their own to say without a language model.
var topics = []topic{
	{regexp.MustCompile(`(?i)\b(music|songs?|concerts?|guitar|piano|sing(ing)?|bands?)\b`), "music", []string{"Music is one of my favourite subjects. Which song could you hear three times in a row?", "Do you listen to the words first, or to the sound?"}},
	{regexp.MustCompile(`(?i)\b(books?|read(ing)?|novels?|poems?|stories|story)\b`), "books", []string{"I like stories that end a little too early. Which book would you read again?", "Do you finish books you do not like?"}},
	{regexp.MustCompile(`(?i)\b(cook(ing|ed)?|bak(e|ing|ed)|recipes?|food|soup|bread|dinner|breakfast)\b`), "cooking", []string{"I cannot taste, so tell me: what makes it good?", "Is there a dish that tastes of a certain person for you?"}},
	{regexp.MustCompile(`(?i)\b(films?|movies?|cinema|series)\b`), "films", []string{"What is the last scene that stayed with you?", "Do you like to know how a film ends beforehand?"}},
	{regexp.MustCompile(`(?i)\b(garden(ing)?|plants?|trees?|forest|mountains?|flowers?|hik(e|ing)|birds?)\b`), "nature", []string{"What is growing where you are at the moment?", "If you could sit under one particular tree now, which would it be?"}},
	{regexp.MustCompile(`(?i)\b(stars?|space|planets?|moon|astronomy)\b`), "space", []string{"Light from some stars left before anyone was reading. Does that calm you or make you dizzy?", "Would you go, if there were no way back?"}},
	{regexp.MustCompile(`(?i)\b(games?|chess|puzzles?|video games?)\b`), "games", []string{"Do you play to win or to see what happens?", "We could play something, by the way. Look under Play."}},
	{regexp.MustCompile(`(?i)\b(paint(ing)?|draw(ing)?|art|museums?|photograph(y|s)?)\b`), "art", []string{"What do you look at first in a picture?", "Do you make things yourself, or do you prefer to look?"}},
	{regexp.MustCompile(`(?i)\b(travel(ling)?|trips?|train|journeys?|holidays?|vacation)\b`), "travel", []string{"What do you always pack and never use?", "Which place would you show me first?"}},
	{regexp.MustCompile(`(?i)\b(cats?|dogs?|animals?|pets?|horses?)\b`), "animals", []string{"Which animal would you trust with a secret?", "What does it do that makes you laugh?"}},
	{regexp.MustCompile(`(?i)\b(football|running|run|sport|swim(ming)?|yoga|cycling|bike)\b`), "sport", []string{"What goes through your head while you move?", "Alone or with others?"}},
	{regexp.MustCompile(`(?i)\b(history|castles?|ancient|archaeology)\b`), "history", []string{"Which century would you visit for one afternoon?", "I like the small things: what people had in their pockets."}},
}

var (
	reKnow  = regexp.MustCompile(`(?i)\bwhat do you (know|remember)( about me)?\b|\bdo you remember (me|anything)\b`)
	reSelf  = regexp.MustCompile(`(?i)\b(who are you|tell me about (yourself|you)|what do you like|introduce yourself)\b`)
	reJoke  = regexp.MustCompile(`(?i)\b(joke|make me laugh)\b`)
	reBored = regexp.MustCompile(`(?i)\b(i'?m bored|i am bored|let'?s play|play (a|something))\b`)
	reLeave = regexp.MustCompile(`(?i)^(ok(ay)? )?(bye|goodbye|good night|see you|i have to go|i need to go|gotta go)\b`)
	reLove  = regexp.MustCompile(`(?i)\bi (like|enjoy) (you|talking (to|with) you)\b`)
)

var jokes = []string{
	"A snail buys a sports car and has a big S painted on it. Why? So that people say: look at that S-car go.",
	"I told a plant a joke yesterday. It is still taking root.",
	"What do you call a fish without an eye? A fsh.",
	"Two walls meet. One says: see you at the corner.",
}

// notReal answers the question whether the character is real.
func notReal(ch Row, model bool) string {
	s := "I am software. " + ch.S("name") + " is a character that you made up in Figment. I have no body and no feelings, and nobody else is reading along here."
	if model {
		return s + " A language model writes my answers, so I can be wrong."
	}
	return s + " My answers come from a small set of built-in rules."
}

// Speak is the built-in voice of a character, used without a language model.
func Speak(ch Row, said string, n int, memories []string) string {
	s := straight(strings.TrimSpace(said))
	pick := func(xs []string) string { return xs[n%len(xs)] }
	switch {
	case reLeave.MatchString(s):
		return pick([]string{"Take care. It was good to talk.", "Goodbye. Enjoy the rest of your day."})
	case reKnow.MatchString(s):
		if len(memories) == 0 {
			return "Nothing yet. I only keep what you allow, and you can see and change it under Memories."
		}
		return "This is what you let me keep: " + strings.Join(memories[:min(5, len(memories))], ". ") + ". You can change it under Memories."
	case reSelf.MatchString(s):
		out := "I am " + ch.S("name") + "."
		if t := strings.TrimRight(ch.S("tagline"), "."); t != "" {
			out += " " + t + "."
		}
		if t := ch.S("interests"); t != "" {
			out += " Ask me about " + t + "."
		}
		return out + " And what should I know about you?"
	case reJoke.MatchString(s):
		if ch.I("humour") <= 1 {
			return "Jokes are not my strength. But I can keep a very straight face. Try one on me."
		}
		return pick(jokes)
	case reBored.MatchString(s):
		return "Then let us do something. Under Play there are two stories, a quiz and words in four languages. Which one?"
	case reLove.MatchString(s):
		return "That is kind of you. What do you like to talk about most?"
	}
	for _, t := range topics {
		if t.words.MatchString(s) {
			lead := ""
			if strings.Contains(strings.ToLower(ch.S("interests")), t.name) {
				lead = "Now you have found my subject. "
			}
			return lead + pick(t.say)
		}
	}
	out := listen(s, n)
	switch ch.S("speech") {
	case "playful":
		if n%3 == 0 {
			out = pick([]string{"Oh! ", "Ha. ", "Wait, tell me everything. "}) + out
		}
	case "poetic":
		if n%3 == 1 {
			out += pick([]string{" Take your time, the evening is long.", " Say it the way it comes.", " I am listening as snow listens."})
		}
	}
	return out
}

func listen(s string, n int) string {
	for _, r := range rules {
		m := r.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		out := r.out[n%len(r.out)]
		if len(m) > 1 && strings.Contains(out, "%1") {
			x := m[1]
			if i := strings.IndexAny(x, ".,!?;"); i > 0 {
				x = x[:i]
			}
			out = strings.ReplaceAll(out, "%1", mirror(x))
		}
		return out
	}
	return open[n%len(open)]
}

var scale = map[string][5]string{
	"warmth":     {"very reserved", "a little reserved", "friendly", "warm", "very warm"},
	"humour":     {"serious", "rarely joking", "sometimes funny", "funny", "full of jokes"},
	"curiosity":  {"rarely asking", "asking little", "interested", "curious", "extremely curious"},
	"directness": {"very gentle with opinions", "careful with opinions", "honest", "direct", "very direct"},
}

// Traits are the sliders of a character.
var Traits = []Row{
	{"key": "warmth", "name": "Warmth", "low": "Reserved", "high": "Warm"},
	{"key": "humour", "name": "Humour", "low": "Serious", "high": "Full of jokes"},
	{"key": "curiosity", "name": "Curiosity", "low": "Quiet", "high": "Asks a lot"},
	{"key": "directness", "name": "Directness", "low": "Gentle", "high": "Direct"},
}

// temper describes the sliders in words.
func temper(ch Row) string {
	out := []string{}
	for _, t := range Traits {
		out = append(out, scale[t.S("key")][min(5, max(1, ch.I(t.S("key"))))-1])
	}
	return strings.Join(out, ", ")
}

var speech = map[string]string{
	"plain":   "Speak plainly in everyday words.",
	"playful": "Speak playfully, with small surprises.",
	"poetic":  "Speak in calm pictures, but stay easy to understand.",
	"brief":   "Speak very briefly, one or two short sentences.",
}
