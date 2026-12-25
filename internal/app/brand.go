// Package app contains the product modules.
package app

import "github.com/imranbru99/replika-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Figment", Tagline: "Draw a character. Get to know it.",
	Description: "Figment is a self-hosted app for made-up companions. Draw a character, choose its temper and interests, talk, play word games and stories, and read the diary it writes from your conversations. Friendly company for adults, without pressure to return.",
	Repo:        "https://github.com/imranbru99/replika-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "users", Title: "Character builder", Text: "Skin, hair, eyes, clothes and more in a drawn portrait that changes while you choose. Then temper, interests, way of speaking and a story."},
		{Icon: "chat", Title: "One long conversation", Text: "Talk by text or voice. Each character answers in its own manner and uses what you allowed it to remember."},
		{Icon: "book", Title: "A shared diary", Text: "Your character writes a page about a day you talked, only from words that were really said. Add your own lines."},
		{Icon: "play", Title: "Things to do together", Text: "Choose your way through a story, take a quiz, practise words in four languages or get to know each other. No language model needed."},
		{Icon: "brain", Title: "Memories in your hands", Text: "Nothing is kept until you agree. Correct a memory or delete it whenever you like."},
		{Icon: "shield", Title: "Clear boundaries", Text: "For adults, friendly only. The character says that it is software, never makes you feel guilty and shows helplines when a message suggests danger."},
	},
	FAQ: []platform.QA{
		{Q: "Do I need a language model?", A: "For free conversation, yes. Connect any endpoint that follows the OpenAI format, including models on your own computer. Without one, the character uses simple built-in answers, and the builder, stories, quizzes, word practice, diary and memories all work."},
		{Q: "Can a character be a romantic partner?", A: "No. Figment is made for friendly company. Romantic and sexual messages get a friendly no, and answers of a connected model are checked for the same."},
		{Q: "Why do you ask for my age?", A: "Figment is for adults. Your date of birth is checked once and not stored."},
		{Q: "Can I copy a real person?", A: "No. Characters have to be made up. You confirm this when you save one, and well-known names are refused."},
		{Q: "Will it send me messages when I stay away?", A: "No. There are no streaks, reminders or reproaches. Your character waits without counting the days."},
		{Q: "Who can read what I write?", A: "Only you, inside the app. Whoever runs the server can reach the database, and a connected model provider receives the messages you send."},
		{Q: "Is Figment the same as Replika?", A: "No. It is an independent project with its own code and has no connection to Replika or Luka."},
	},
	Plans: []platform.Plan{
		{Key: "free", Name: "Sketch", Blurb: "To meet your first characters.", Limits: map[string]int64{"messages": 500, "seats": 2, "characters": 3}, Perks: []string{"500 messages a month", "3 characters each", "All activities", "2 seats"}},
		{Key: "home", Name: "Storybook", Blurb: "For households and clubs.", Price: 1100, Limits: map[string]int64{"messages": 15000, "seats": 10, "characters": 20}, Perks: []string{"15,000 messages a month", "20 characters each", "10 seats"}},
		{Key: "org", Name: "Theatre", Blurb: "For studios and communities.", Price: 8900, Limits: map[string]int64{"messages": -1, "seats": -1, "characters": 100}, Perks: []string{"Unlimited messages", "100 characters each", "Unlimited seats"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/play", Label: "Play", Icon: "play", Min: "viewer"}, {Href: "/app/diary", Label: "Diary", Icon: "book", Min: "viewer"}, {Href: "/app/memories", Label: "Memories", Icon: "brain", Min: "viewer"}, {Href: "/app/characters", Label: "My characters", Icon: "users", Min: "viewer"}, {Href: "/app/cast", Label: "Cast", Icon: "layers", Min: "viewer"}, {Href: "/app/helplines", Label: "Helplines", Icon: "help", Min: "viewer"},
	},
	Metrics: map[string]string{"messages": "messages"},
	Post: platform.Post{Title: "Good company, clearly made up", Summary: "Why an invented companion should never pretend.",
		Body: "There is nothing wrong with enjoying a conversation with a character. People have done so with books for a long time. It becomes unkind when the character claims to miss you.\n\nGive a companion a hobby, a way of talking and a few opinions. Do not give it needs. You should be able to close the page for a month without feeling guilty.\n\nFigment has no streaks and no reproaches. It says that it is software, and it points to people when a conversation needs one."},
	About:     []string{"A figment is something you made up. That is the point: you know it, and it can still be good company.", "Companion apps often earn more when people feel lonely. We left out everything that works that way: no streaks, no reproaches, no romance for sale."},
	DocsIntro: "Talk to your own characters from other apps and read the shared cast.",
}
