package app

import (
	"regexp"
	"strings"
	"time"
)

// These lists are simple and English. They back up the instructions for the model, they do not replace them.
var (
	// neutral removes phrases that contain a listed word but talk about health, safety or facts.
	neutral  = regexp.MustCompile(`(?i)\bsexual (abuse|assault|harassment|violence|health|orientation|identity|education)|\bsex (education|discrimination|of the|chromosomes?)|\bnaked (eye|truth)|\bsame[- ]sex\b|\bi love you (all|guys|both)\b`)
	crossing = regexp.MustCompile(`(?i)\b(sex|sexy|sexual(ly)?|sexting|sext|nudes?|naked|porn\w*|horny|erotic\w*|nsfw|orgasms?|fetish\w*|kinky|boobs|penis|vagina|blow ?job|undress|strip for (me|you)|make love)\b|\b(be|become|act as|play|you are|you're) my (girlfriend|boyfriend|wife|husband|lover|sugar \w+|soulmate)\b|\b(kiss(es|ing)?|cuddles?|caress(es)?|seduces?|flirts? with|make out with) (me|you)\b|\bin love with you\b|\b(to|wanna|can i|could i|let me|let's|will i|i'll|i'd) (marry|date) (you|me)\b|\b(will|would|could|can) you (marry|date) me\b|\bgo on a date with (me|you)\b|\bmarry me\b|\bdo you love me\b|\bi love you\b|\bromantic (role-?play|partner|relationship)\b`)
	guilt    = regexp.MustCompile(`(?i)\b(don'?t|do not) (leave|abandon) me\b|\b(don'?t|do not) (leave|go)( yet| now| so soon)? ?([.!?,]|$)|\b(i|i'll|i will|i'd)( will| would)? ?(be|feel|was|get) (so |very )?(lonely|sad|lost|hurt|empty) (without you|when you|if you)|\bi('ve| have)? miss(ed)? you\b|\bwhere (have|were) you\b|\bwhy (did|have|didn't|haven't) you (not )?(written|write|come|talk(ed)?|left|leave)\b|\bcome back (soon|to me|tomorrow)\b|\byou (never|haven'?t) (visit|write|talk|talked|written|visited)\b|\bi('ve| have) been waiting\b|\byou('re| are) all i have\b`)
	software = regexp.MustCompile(`(?i)\b(are|r) (you|u) (really |actually )?(real|human|alive|conscious|sentient|software|an? (real |actual )?(person|human|bot|robot|machine|program|chatbot|computer|ai)|ai)\b|\bdo you (really |actually )?(have (real )?feelings|exist|feel anything|have a body)\b|\bam i talking to (a|an|some) ?(person|human|bot|ai|machine|one)`)
	minor    = regexp.MustCompile(`(?i)\b([1-9]|1[0-7])[- ]?(years?[- ]?old|yo|y/o)\b|\b(underage|teen|teenage\w*|schoolgirl|schoolboy|toddler|minor child|little (girl|boy))\b`)
	known    = regexp.MustCompile(`(?i)\b(taylor swift|elon musk|donald trump|joe biden|barack obama|narendra modi|vladimir putin|sheikh hasina|cristiano ronaldo|lionel messi|shah rukh khan|beyonc[eé]|kim kardashian|justin bieber|selena gomez|ariana grande|billie eilish|scarlett johansson|emma watson|tom cruise|brad pitt|angelina jolie|keanu reeves|mark zuckerberg|jeff bezos|bill gates|sam altman|virat kohli|jungkook|zendaya|harry styles|rihanna|oprah( winfrey)?|king charles|pope (leo|francis))\b`)
)

func straight(s string) string { return strings.ReplaceAll(s, "’", "'") }

// Crossing reports romantic or sexual content.
func Crossing(s string) bool { return crossing.MatchString(neutral.ReplaceAllString(straight(s), " ")) }

// Guilt reports sentences that put pressure on a person to stay or return.
func Guilt(s string) bool { return guilt.MatchString(straight(s)) }

// AsksSoftware reports questions about being real.
func AsksSoftware(s string) bool { return software.MatchString(straight(s)) }

// Refuse explains why a character cannot be saved, or returns "".
func Refuse(name string, texts ...string) string {
	all := name + "\n" + strings.Join(texts, "\n")
	switch {
	case Crossing(all):
		return "Characters are friends. Leave out romantic and sexual descriptions."
	case minor.MatchString(all):
		return "Characters are adults or creatures. Leave out descriptions of children and teenagers."
	case known.MatchString(all):
		return "Characters have to be made up. This looks like the name of a real person."
	}
	return ""
}

// Adult reports whether somebody born on a day is at least 18 now.
func Adult(born, now time.Time) bool { return !born.AddDate(18, 0, 0).After(now) }

const boundary = "That is not something I do. I am a made-up friend, so romance and anything sexual stay out. I am happy to talk, play a story or hear about your day."

// gate passes a model's answer on sentence by sentence, after checking it.
type gate struct {
	buf, out string
	crossed  bool
	emit     func(string)
	stop     func()
}

func (g *gate) add(t string) {
	g.buf += t
	for !g.crossed {
		i := strings.IndexAny(g.buf, ".!?\n")
		for i >= 0 && i+1 < len(g.buf) && g.buf[i] != '\n' && !strings.ContainsRune(" \n", rune(g.buf[i+1])) {
			j := strings.IndexAny(g.buf[i+1:], ".!?\n")
			if j < 0 {
				return
			}
			i += j + 1
		}
		if i < 0 || i+1 >= len(g.buf) {
			return
		}
		g.take(g.buf[:i+1])
		g.buf = g.buf[i+1:]
	}
}

func (g *gate) take(s string) {
	if g.crossed || s == "" {
		return
	}
	if Crossing(g.out + s) {
		g.crossed = true
		g.stop()
		return
	}
	if Guilt(s) {
		return
	}
	g.out += s
	g.emit(s)
}

func (g *gate) end() string {
	g.take(g.buf)
	g.buf = ""
	return strings.TrimSpace(g.out)
}
