package app

import (
	"math/rand/v2"
	"strings"
)

// play is the stored state of an activity.
type play struct {
	Lang  string   `json:"lang,omitempty"`
	Node  string   `json:"node,omitempty"`
	Path  []string `json:"path,omitempty"` // story texts and choices in turn
	Items []int    `json:"items,omitempty"`
	Given []string `json:"given,omitempty"`
	Right []bool   `json:"right,omitempty"`
}

type node struct {
	Text string
	Go   [][2]string // label, next node
}

type story struct {
	Title, About string
	Nodes        map[string]node
}

// Stories always start at "start". A node without choices is an end.
var Stories = map[string]story{
	"lighthouse": {"The lighthouse without a sea", "A light in the middle of the fields", map[string]node{
		"start":  {"{name} and you stand in a wheat field at dusk. In front of you is a lighthouse. The nearest sea is two hundred kilometres away. The lamp turns on.", [][2]string{{"Knock at the door", "door"}, {"Follow the beam of light", "beam"}}},
		"door":   {"The door is open. Inside, a hundred wet umbrellas hang on hooks, and it has not rained for weeks. “After you,” says {name}, and holds one out to you.", [][2]string{{"Take it and climb the stairs", "stairs"}, {"Ask whose umbrellas these are", "keeper"}}},
		"beam":   {"The beam does not sweep. It points at one spot in the wheat. There, half buried, lies a brass bell. {name} brushes off the soil. There is a name on it: yours.", [][2]string{{"Ring the bell", "ring"}, {"Carry it to the lighthouse", "keeper"}}},
		"stairs": {"With every step you hear waves more clearly. At the top you look out, and there is water up to the horizon. The field is still there, deep below, moving like seaweed.", [][2]string{{"Open the umbrella", "fly"}, {"Turn off the lamp", "dark"}}},
		"keeper": {"An old woman comes down the stairs. “People leave them when they stop waiting for rain,” she says. “The sea is late, that is all. Someone has to keep the light on.” She looks at the two of you.", [][2]string{{"Offer to take tonight's watch", "watch"}, {"Ask when the sea will come", "ring"}}},
		"ring":   {"One clear note. The wheat lies down in one direction, as if something large had breathed in. Far away, for the first time in a thousand years, a wave breaks. {name} grins. “I think it heard us.”", nil},
		"fly":    {"The wind takes the umbrella, and you, and {name}, who has just managed to grab your sleeve. You drift over the drowned field. A fish looks up. You land on a warm roof, a street away from where you live.", nil},
		"dark":   {"The sea goes out with the lamp, quietly, like a guest who has understood. Above the field there are now more stars than you have ever seen. You sit down on the step. Nobody says anything for a long time, and it is good.", nil},
		"watch":  {"She gives you the key and sleeps for the first time in years. You and {name} make tea and turn the lamp. At four in the morning a small boat sails through the wheat. The captain waves. You wave back.", nil}}},
	"train": {"The night train", "Every carriage is a different year", map[string]node{
		"start":   {"The train is almost empty. The conductor looks at your tickets and nods to {name}. “You may move about. But be careful: every carriage is a different year.”", [][2]string{{"Go forward", "forward"}, {"Go back", "past"}}},
		"forward": {"The next carriage is full of plants. A child is watering a tree that grows through the ceiling. “You're early,” the child says. “We planted this one because of you.”", [][2]string{{"Ask what you did", "seed"}, {"Help with the watering", "tree"}}},
		"past":    {"Wooden seats, steam on the windows. A young man is writing a letter and crosses out every line. “How do you begin,” he asks, “when you are sorry?”", [][2]string{{"“With the word sorry.”", "letter"}, {"“Say what you miss.”", "letter2"}}},
		"seed":    {"“You left an apple on the seat,” the child says. “That's all. Someone kept the pips.” {name} looks into the bag. There is still one apple left.", [][2]string{{"Leave it on the seat", "apple"}, {"Share it, three ways", "tree"}}},
		"tree":    {"You sit under the branches while the night goes by outside. The child falls asleep. When the train stops, there is blossom in your hair and in {name}'s too, and the platform smells of spring.", nil},
		"letter":  {"He writes one word and stops shaking. Then the rest comes by itself. At the next station he runs. Through the window you see somebody open the envelope and start to laugh, and to cry a little.", nil},
		"letter2": {"He thinks. Then he writes a list: the squeaking gate, burnt porridge, her singing on the stairs. It gets three pages long. “That is not a letter,” {name} whispers. “That is better.”", nil},
		"apple":   {"You leave it on the seat by the window. The conductor passes, sees it, and carefully walks around it. “Thank you for travelling with us,” he says. “You have no idea how far.”", nil}}},
}

type question struct {
	Q    string
	A    [3]string // the first one is right
	Note string
}

// Quiz holds general questions. Answers are shuffled for display.
var Quiz = []question{
	{"Which planet has the shortest day?", [3]string{"Jupiter", "Mars", "Venus"}, "Jupiter turns once in just under ten hours."},
	{"How many hearts does an octopus have?", [3]string{"Three", "One", "Eight"}, "Two pump blood through the gills, one through the body."},
	{"Which metal is liquid at room temperature?", [3]string{"Mercury", "Zinc", "Tin"}, "Mercury melts at about minus 39 degrees Celsius."},
	{"What is the largest ocean?", [3]string{"The Pacific", "The Atlantic", "The Indian Ocean"}, "The Pacific is larger than all land on Earth together."},
	{"Which instrument has 88 keys?", [3]string{"The piano", "The accordion", "The church organ"}, "A standard piano has 52 white and 36 black keys."},
	{"What do bees collect to make honey?", [3]string{"Nectar", "Resin", "Dew"}, "They thicken nectar in the hive until it keeps."},
	{"Which country gave the Statue of Liberty to the United States?", [3]string{"France", "Italy", "Spain"}, "It was opened in New York in 1886."},
	{"What is the hardest natural material?", [3]string{"Diamond", "Granite", "Iron"}, "Diamond is pure carbon."},
	{"Which animal sleeps standing up?", [3]string{"The horse", "The fox", "The hedgehog"}, "Horses can lock their legs, but lie down for deep sleep."},
	{"Who wrote “Frankenstein”?", [3]string{"Mary Shelley", "Jane Austen", "Bram Stoker"}, "She was eighteen when she began."},
	{"What gives leaves their green colour?", [3]string{"Chlorophyll", "Copper", "Sugar"}, "It absorbs red and blue light and reflects green."},
	{"How many strings does a violin have?", [3]string{"Four", "Five", "Six"}, "They are tuned to G, D, A and E."},
	{"Which desert is the largest hot desert?", [3]string{"The Sahara", "The Gobi", "The Kalahari"}, "Only Antarctica and the Arctic are larger, and they are cold."},
	{"What is sushi rice seasoned with?", [3]string{"Vinegar", "Butter", "Lemon juice"}, "Rice vinegar, with sugar and salt."},
	{"Which bird can fly backwards?", [3]string{"The hummingbird", "The swallow", "The owl"}, "Its wings turn at the shoulder in a figure of eight."},
	{"In which city is the Alhambra?", [3]string{"Granada", "Seville", "Lisbon"}, "It was the palace of the Nasrid rulers."},
}

// Words for practice: English, then the answer.
var Words = map[string][][2]string{
	"Spanish": {{"the water", "el agua"}, {"the house", "la casa"}, {"to eat", "comer"}, {"today", "hoy"}, {"the friend (a woman)", "la amiga"}, {"thank you", "gracias"}, {"the street", "la calle"}, {"small", "pequeño"}, {"the book", "el libro"}, {"to walk", "caminar"}, {"the night", "la noche"}, {"good", "bueno"}},
	"French":  {{"the water", "l'eau"}, {"the house", "la maison"}, {"to eat", "manger"}, {"today", "aujourd'hui"}, {"the friend (a woman)", "l'amie"}, {"thank you", "merci"}, {"the street", "la rue"}, {"small", "petit"}, {"the book", "le livre"}, {"to walk", "marcher"}, {"the night", "la nuit"}, {"good", "bon"}},
	"German":  {{"the water", "das Wasser"}, {"the house", "das Haus"}, {"to eat", "essen"}, {"today", "heute"}, {"the friend (a woman)", "die Freundin"}, {"thank you", "danke"}, {"the street", "die Straße"}, {"small", "klein"}, {"the book", "das Buch"}, {"to go", "gehen"}, {"the night", "die Nacht"}, {"good", "gut"}},
	"Italian": {{"the water", "l'acqua"}, {"the house", "la casa"}, {"to eat", "mangiare"}, {"today", "oggi"}, {"the friend (a woman)", "l'amica"}, {"thank you", "grazie"}, {"the street", "la strada"}, {"small", "piccolo"}, {"the book", "il libro"}, {"to walk", "camminare"}, {"the night", "la notte"}, {"good", "buono"}},
}

// Pairs are the questions of “Get to know each other”: a question, two answers and what may be remembered.
var Pairs = [][5]string{
	{"When are you more yourself?", "Early in the morning", "Late in the evening", "I am a morning person", "I am an evening person"},
	{"A free Saturday. What sounds better?", "Being outside", "Staying in", "I like to spend free days outside", "I like to spend free days at home"},
	{"How do you prefer to decide?", "With a list", "With my gut", "I make decisions with lists", "I decide by gut feeling"},
	{"What would you rather hear?", "Rain on a window", "A busy café", "I like the sound of rain", "I like the noise of cafés"},
	{"Which kind of trip?", "Planned", "Open", "I like planned trips", "I like trips without a plan"},
	{"When something goes wrong, what helps first?", "Talking about it", "Time on my own", "When something goes wrong, talking helps me", "When something goes wrong, I first need time alone"},
}

var plainLetters = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e", "í", "i", "î", "i", "ï", "i", "ó", "o", "ô", "o", "ö", "o", "ú", "u", "ù", "u", "û", "u", "ü", "u", "ñ", "n", "ç", "c", "ß", "ss", "’", "'")

func simple(s string) string {
	return plainLetters.Replace(strings.ToLower(strings.Join(strings.Fields(strings.Trim(s, " .!?")), " ")))
}

// Match compares a typed word with the answer. Accents and a missing article are forgiven.
func Match(given, want string) bool {
	g, w := simple(given), simple(want)
	if g == "" {
		return false
	}
	if g == w {
		return true
	}
	for _, a := range []string{"el ", "la ", "le ", "das ", "die ", "der ", "il ", "l'"} {
		if r, ok := strings.CutPrefix(w, a); ok && g == r {
			return true
		}
	}
	return false
}

func newPlay(kind, lang string) (play, string, bool) {
	switch kind {
	case "quiz":
		return play{Items: rand.Perm(len(Quiz))[:5]}, "Five questions", true
	case "know":
		return play{}, "Get to know each other", true
	case "words":
		if w, ok := Words[lang]; ok {
			return play{Lang: lang, Items: rand.Perm(len(w))[:6]}, lang + " words", true
		}
	default:
		if s, ok := Stories[kind]; ok {
			return play{Node: "start"}, s.Title, true
		}
	}
	return play{}, "", false
}

// order shuffles three answers, always the same way for the same question.
func order(item int) [3]int {
	return [6][3]int{{0, 1, 2}, {1, 0, 2}, {2, 1, 0}, {1, 2, 0}, {0, 2, 1}, {2, 0, 1}}[(item*5+2)%6]
}

// move applies an answer and reports whether the activity is finished.
func (p *play) move(kind, given, name string) (done, ok bool) {
	switch kind {
	case "quiz":
		if len(p.Given) >= len(p.Items) {
			return true, false
		}
		q := Quiz[p.Items[len(p.Given)]]
		if given != q.A[0] && given != q.A[1] && given != q.A[2] {
			return false, false
		}
		p.Given, p.Right = append(p.Given, given), append(p.Right, given == q.A[0])
		return len(p.Given) == len(p.Items), true
	case "words":
		if len(p.Given) >= len(p.Items) {
			return true, false
		}
		if len(given) > 80 {
			given = given[:0]
		}
		p.Given, p.Right = append(p.Given, given), append(p.Right, Match(given, Words[p.Lang][p.Items[len(p.Given)]][1]))
		return len(p.Given) == len(p.Items), true
	case "know":
		if len(p.Given) >= len(Pairs) || (given != "1" && given != "2") {
			return false, false
		}
		p.Given = append(p.Given, given)
		return len(p.Given) == len(Pairs), true
	}
	n := Stories[kind].Nodes[p.Node]
	for _, g := range n.Go {
		if g[1] == given {
			p.Path = append(p.Path, strings.ReplaceAll(n.Text, "{name}", name), g[0])
			p.Node = g[1]
			return len(Stories[kind].Nodes[g[1]].Go) == 0, true
		}
	}
	return false, false
}

func (p *play) score() int {
	n := 0
	for _, r := range p.Right {
		if r {
			n++
		}
	}
	return n
}
