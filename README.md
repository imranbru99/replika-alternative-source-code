<p align="center"><img src="web/static/icon.svg" width="72" alt="Figment logo"></p>
<h1 align="center">Figment: Replika alternative in Go</h1>
<p align="center">Draw a character, shape its temper and get to know it. Self-hosted, for adults, friendly only.<br>Full source code: public site, user panel, team roles, billing, support desk and admin.</p>

![A conversation with a character in Figment](docs/screenshots/talk.jpg)

## What it does

Every person makes their own characters. A character has a drawn face, a temper, interests and a story, and answers in its own manner.

- **Character builder**: nine groups of portrait parts, four sliders (warmth, humour, curiosity, directness), interests, way of speaking and a backstory. The portrait is drawn as SVG by the server and changes its expression while you talk
- **Conversation** by text or voice, with answers shown sentence by sentence
- **Diary**: the character writes a page about a day on which you talked, from what was said. You can add your own lines
- **Memories by consent**: the character asks before it keeps something. Correct or delete each memory
- **Things to do**: two branching stories, a quiz, word practice in Spanish, French, German and Italian, and a round to get to know each other. All of it works without a language model
- **So far**: a plain history of what you did together, without streaks or counters
- **Cast**: a shared set of characters to start from, managed by the workspace. Everyone gets a copy of their own
- **Your data**: download everything as JSON or delete it with one button

Speech recognition runs in the browser and needs Chrome, Edge or Safari; some browsers send the sound to their maker's servers.

## Boundaries built into the code

| Boundary | How it works |
| --- | --- |
| Adults only | Date of birth before first use, in the app and the API. It is checked and not stored. After an age under 18 the form stays closed for a day |
| Friendly only | Romantic and sexual messages get a friendly no and never reach the model. Model answers are checked sentence by sentence before they are shown |
| No pretending | “Are you real?” is always answered by fixed text: the character is software |
| No pressure | No streaks, reminders or reproaches. Sentences such as “I missed you” are removed from model answers |
| No real people | Characters must be declared as made up. A short list of well-known names and descriptions of minors are refused |
| Care | A message that suggests danger gets a fixed answer with your helplines at once, even when the message quota is used up |

These checks are lists of English phrases on top of the instructions for the model. They catch common cases and will miss others, especially in other languages.

## Screenshots

| Character builder | Play |
| --- | --- |
| ![Character builder with portrait parts](docs/screenshots/builder.jpg) | ![Stories, quiz and word practice](docs/screenshots/play.jpg) |

| A story with choices | Diary |
| --- | --- |
| ![Branching story](docs/screenshots/story.jpg) | ![Diary page written by a character](docs/screenshots/diary.jpg) |

| Memories | Quiz |
| --- | --- |
| ![Memories to correct or forget](docs/screenshots/memories.jpg) | ![Quiz result](docs/screenshots/quiz.jpg) |

| A clear no to romance | Helplines in a hard moment |
| --- | --- |
| ![The character declines romance](docs/screenshots/boundary.jpg) | ![Care answer with helplines](docs/screenshots/care.jpg) |

| Starting characters | Before the first use |
| --- | --- |
| ![Cast of starting characters](docs/screenshots/choose.jpg) | ![Age confirmation](docs/screenshots/welcome.jpg) |

| Public site | Mobile |
| --- | --- |
| ![Home page](docs/screenshots/home.jpg) | <img src="docs/screenshots/mobile.jpg" width="260" alt="Conversation on a phone"> |

## API example

```bash
curl http://127.0.0.1:8080/api/v1/characters \
  -H "Authorization: Bearer $API_KEY"

curl -X POST http://127.0.0.1:8080/api/v1/say \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"character": 1, "text": "I baked bread today"}'
```

The answer contains `reply`, `engine` and `kind`. When `kind` is `care`, show the `helplines` from the answer to the person at once. A key reaches only the characters of the person who created it.

## Business features in every workspace

| Area | What is included |
| --- | --- |
| Public site | Home, features, pricing, about, FAQ, blog, contact, status, API docs, terms, privacy, sitemap |
| Accounts | Sign-up, sign-in, password reset, device list, rate limits |
| Teams | Several workspaces per user, email invitations, seat limits |
| Billing | Plans with enforced limits, invoices, manual payment approval, Stripe Checkout with signed webhooks |
| Support | Ticket threads between customers and staff |
| API | REST API, scoped keys (read-only or read and write), 120 requests a minute per key |
| Data | Search, filters and CSV export in every module |
| Administration | Users, workspaces, invoices, support desk, messages, blog, email log, audit log, settings |
| Live updates | Notifications over server-sent events |

## Roles

| Role | Access |
| --- | --- |
| Owner | Everything in the workspace, including plan and payments |
| Manager | Team, cast, helplines, API keys, model connection, activity log |
| Editor | The same as Viewer. The role is there for modules you add |
| Viewer | Own characters, conversations, diary, memories and games; read the cast |
| Support (platform) | Users and workspaces (read), tickets, contact messages |
| Administrator (platform) | The whole installation |

No role, including owner and administrator, can open the characters, conversations, memories or diary of another person in the app. Whoever runs the server can reach the database.

## Quick start

You need Go 1.27 or newer, or Docker.

```bash
git clone https://github.com/imranbru99/replika-alternative-source-code.git
cd replika-alternative-source-code
go run . -demo
```

Open http://127.0.0.1:8080 and sign in with `owner@demo.test` and `demo-pass-2026`. The same password works for `admin@`, `support@`, `manager@`, `editor@` and `viewer@demo.test`. The `-demo` flag is for local testing only.

### Production

```bash
cp .env.example .env
# set BASE_URL, ADMIN_EMAIL and ADMIN_PASSWORD in .env
docker compose up -d --build
```

Put a reverse proxy with HTTPS in front of port 8080 and set `TRUST_PROXY=true` in `.env`, so that limits count each visitor and not the proxy. The proxy has to add the visitor's address to `X-Forwarded-For`, and port 8080 should be reachable only through it. Back up the `data` volume: it holds the database and the encryption key.

## Connecting a language model

Free conversation works best with a model. Figment uses any endpoint that follows the OpenAI chat completions format (OpenAI, OpenRouter, Groq, vLLM, Ollama and others). The model receives the character, the recent messages, the time and the memories the person agreed to; for a diary page it receives the messages of that day, without the hard moments and declined messages. Without a model, a simple built-in voice answers in English from short rules, and every other part works the same.

Set it for the whole server with `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL`, or per workspace under **Settings**. Keys are stored encrypted with AES-GCM.

To let workspaces use a model on a private address, set `ALLOW_PRIVATE_NETWORK=true`. It is off by default so that users cannot reach your internal network.

## Technology

- Go with the standard library HTTP server, router and templates
- SQLite in WAL mode through a pure Go driver, so there is no CGO and no separate database
- Server-rendered pages with a small amount of plain JavaScript, no front-end build step
- One binary with every template and asset embedded
- PBKDF2 password hashing, cross-origin request protection, content security policy, private-address blocking for outgoing requests

```
main.go              start-up and shutdown
internal/platform    accounts, roles, billing, support, administration, module engine
internal/agent       model client and network safety
internal/app         product modules
web                  templates, styles, scripts
```

Run the checks with `go vet ./... && go test ./...`.

## Known limits

- One server process per database. SQLite suits small and medium teams, not multi-server clusters.
- Paid plans last one month and are renewed by a new payment. There is no automatic card renewal.
- The Docker files are provided as a starting point and were not run in the release checks.
- Stripe and email need your own accounts and keys. Test them with your credentials before launch.
- The terms and privacy pages are templates and need legal review.

## License

[MIT](LICENSE)

Figment is an independent project with its own code and design. It is not affiliated with, endorsed by or derived from Replika or Luka, Inc. That name is used only to describe the kind of software this is an alternative to.

Figment is not a medical device, a therapist or an emergency service. The check for danger will miss messages. Review the helplines for your country, and the age rules that apply to you, before you invite people.

## Contact

Built and maintained by **Imran Ahmed**. For custom development, installation, integrations or a tailored version of this project:

- Contact: https://imrandev.bd/contact
- Website: https://imrandev.bd
- GitHub: https://github.com/imranbru99
