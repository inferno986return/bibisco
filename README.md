# Bibis-go

**Bibis-go** is a lightweight, experimental Go + Wails + SQLite fork of the free [bibisco Community Edition](https://bibisco.com/) novel-writing software—built to port the application off the Electron framework while learning how to build complex apps in Go with Google Gemini and Antigravity.

The goal is a fast, low-memory application that uses substantially fewer system resources than the original Electron-based bibisco. **A core aim of this project is to reach bibisco Community Edition feature parity and add unique, interesting features to expand upon bibisco without encroaching on the upstream paid Supporters Edition.** *(Ironically, I only became aware of bibisco through the [Electron apps showcase](https://www.electronjs.org/apps)!)*

---

## Building & Running

Bibis-go ships with **two ways to run**—a pure-Go standalone local web server (works anywhere with zero GUI dependencies, ideal for WSL2 or quick testing) and a native **Wails v2** desktop application.

**Zero Node.js / npm required:** HTMX, Quill v2, locales, HTML templates, and bundled fonts are embedded straight into the Go binary, and SQLite runs via pure-Go `modernc.org/sqlite` (no C SQLite library required).

### Prerequisites

* **Go 1.26+** (check with `go version`; see [go.dev/dl](https://go.dev/dl/))
* **Git** to clone the repository

```bash
git clone https://github.com/inferno986return/bibisco.git
cd bibisco
```

### Option 1: Run in Your Browser (Standalone Web Server)

The fastest way to try Bibis-go on **Linux, WSL2, macOS, or Windows** without installing Wails or desktop WebView libraries:

```bash
go run ./cmd/bibisgo-web
```

Open **`http://127.0.0.1:8787`** in your browser. Need a different port? Pass `-addr`:

```bash
go run ./cmd/bibisgo-web -addr 127.0.0.1:9000
```

To compile a standalone web-server binary you can copy anywhere:

```bash
go build -o bibisgo-web ./cmd/bibisgo-web
```

### Option 2: Build the Native Desktop App (Wails v2)

Install the Wails v2 CLI (make sure your `$(go env GOPATH)/bin` is on your `PATH`) and run `wails doctor` to verify your platform toolchain:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor
```

#### Platform-Specific Requirements

* **Windows 10 / 11:** Microsoft Edge WebView2 Runtime (already pre-installed on modern Windows). Build from PowerShell / Command Prompt:
  ```powershell
  wails build
  ```
  Output binary: `build\bin\bibisgo.exe`.
* **macOS:** Install Xcode Command Line Tools (`xcode-select --install`), then build:
  ```bash
  wails build
  # Or build a Universal binary (Apple Silicon + Intel):
  wails build -platform darwin/universal
  ```
  Output app bundle: `build/bin/bibisgo.app`.
* **GNU/Linux:** Requires a C compiler, `pkg-config`, GTK 3, and WebKit2GTK development headers:
  * **Ubuntu 24.04+ / Debian 13+ (WebKit2GTK 4.1):**
    ```bash
    sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
    wails build -tags webkit2_41
    ```
  * **Ubuntu 22.04 / Debian 12 (WebKit2GTK 4.0):**
    ```bash
    sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.0-dev
    wails build
    ```
  * **Fedora:**
    ```bash
    sudo dnf install gcc pkg-config gtk3-devel webkit2gtk4.1-devel
    wails build -tags webkit2_41
    ```
  * **Arch Linux:**
    ```bash
    sudo pacman -S base-devel gtk3 webkit2gtk-4.1
    wails build -tags webkit2_41
    ```
  Output binary: `build/bin/bibisgo`.
* **WSL2 tip:** For everyday testing inside WSL2, run `go run ./cmd/bibisgo-web` and open `http://127.0.0.1:8787` directly in your Windows browser. To build a native Windows `.exe`, run `wails build` from native Windows PowerShell.

#### Live Development & Useful Environment Variables

* `wails dev` — Launch the desktop shell with live reload while hacking on Go or frontend files.
* `BIBISGO_DATA_DIR=/custom/path` — Override where Bibis-go stores its global SQLite database, logs, temp files, and dictionaries (defaults to your OS config dir under `bibisgo/`).
* `BIBISGO_DEBUG=1` — Enable verbose debug logging for the desktop app.

### Running Tests

```bash
go test ./...
```

To run only the pure-Go internal packages (useful on headless systems without GTK/WebKit headers):

```bash
go test ./internal/...
```

---

## Current Status (`v0.1`)

We are at **v0.1** and pushing toward public release! Needs real-world testing—please report issues if you spot any bugs.

### What's New in Bibis-go

#### Writing, Characters & Worldbuilding
* **OCEAN (Big Five) Personality Profiles** — Interactive 0–100 trait sliders, trait notes, visual character-sheet bars, and 5 dedicated OCEAN questions integrated directly into the Main Character Psychology questionnaire (plus Project Explorer and Story Bible export).
* **Fine-Grained Locations & Hierarchical Sub-locations** — Street address, post/ZIP code, telephone number (with one-click **US fictional `555-01xx`** and **UK Ofcom drama number** helpers), geographic co-ordinates (with a clickable **Google Maps** icon), **what3words** (with a clickable `///` icon), building purpose, Interior/Exterior setting type, and nested sub-location trees.
* **Food & Drink Section** — Define dishes, drinks, banquets, sensory notes, story significance, and optional recipes directly inside your novel (integrated into the Project Dashboard, Project Explorer drawer, FTS5 search, and Story Bible exports).
* **Getting Started Guided Tour** — A Hal-proof, non-blocking interactive tutorial mode.
* **Red Asterisks (`*`) for Mandatory Fields** across creation and editing forms.

#### Writing Tips & Bundled Sample Gallery
* **Writing Tips & Storycraft Reference (`/writing-tips`)** — Humanised, tabbed craft hub covering:
  * **MBTI (Extra Credits Method), OCEAN & Maslow’s Hierarchy of Needs** — Treating Myers-Briggs as a creative shortcut, cast contrast, Inferior Functions under severe stress, and Maslow’s 6-tier motivation pyramid (including **Self-Transcendence**).
  * **The Hero's Journey** (Joseph Campbell & Christopher Vogler) & **The Fool's Journey** (Eden Gray & Rachel Pollack).
  * **Aristotle's *Poetics* & the Classical Unities** — Action, Time, Place, *hamartia*, *peripeteia*, *anagnorisis*, and *catharsis*.
  * **Save the Cat!** — All 15 beats with an interactive **Novel Word-Count Calculator**, all 10 genres, and a **Hero vs. Villain Genre Perspective Clash Builder**.
  * **The Snowflake Method & Pantsing vs. Plotting** — Randy Ingermanson's 10 fractal steps (with direct links to his blog & starter guide) contrasted with Stephen King's "seat-of-the-pants" situational writing style.
  * **Types of Story** — Christopher Booker's Seven Basic Plots, Kurt Vonnegut's Shapes of Stories, Moral Lesson Stories (Aesop's Fables & Parables), the Faustian Bargain archetype, and the 6 classic conflicts.
  * **Verisimilitude** — Making fiction feel true even with dragons: telling details, consistent internal rules, the iceberg rule for research, mundane friction, and the "Tiffany Problem".
  * **Romance, Love & Infatuation** — The 7 Ancient Greek words for love (*éros*, *philía*, *storgḗ*, *agápē*, *lúdus*, *prágma*, *philautía*, plus *manía*), **Infatuation & Limerence** (Dorothy Tennov), Gwen Hayes' *Romancing the Beat* 4-phase structure, classic tropes, **The Hallmark Formula** (cosy small-town / holiday romance), and public-domain masterpieces (*Pride and Prejudice*, *Persuasion*, *Jane Eyre*, *Wuthering Heights*, *Much Ado About Nothing*).
  * **Dystopia, Rebellion & *Fight Club*** — Anthony Burgess's 21-chapter maturity rule (*"A Clockwork Orange Resucked"* — why a story without character change becomes a fable or allegory), six dystopian blueprints (*1984*, *Brave New World*, *A Clockwork Orange*, *The Hunger Games*, *The Maze Runner*, *Divergent*), and Chuck Palahniuk's *Fight Club* / *Consider This* craft lessons.
  * **Scoundrels & Cons** — Scoundrel archetypes including ***Sneaky Pete*** (improvising con artists, gentleman thieves, fixers, tricksters), social engineering & **elicitation** techniques, and **Low-Tech Hacking** (clipboards, tailgating, dumpster diving, physical bypasses, USB drops).
  * **Hacking & Infosec** — Realistic **TTPs** across **Lockheed Martin’s Cyber Kill Chain**, all **14 MITRE ATT&CK® Enterprise Tactics**, **The Diamond Model of Intrusion Analysis** (+ Unified Kill Chain), and **David Bianco’s Pyramid of Pain**; **Threat Actor Types** (APTs, e-Crime, Hacktivists, Insiders, Script Kiddies, Red Teamers); **OWASP Top 10**, **Endpoint Hardening**, and **OT / IoT**; **`nmap`** as a real recon tool & Hollywood movie star (*The Matrix Reloaded*, *Ocean’s 8*, etc.), **Kali Linux**, **Parrot OS**, **Hack The Box**, **TryHackMe**, **Python / Go / Bash**, and **Malware Types** (Virus, Worm, Trojan, Ransomware, Spyware, RAT, Rootkit, Botnet, Wiper).
  * **Survival & Fieldcraft** — The Rule of Threes, S.T.O.P. priorities, real survival trade-offs, and authentic survival books including **US Military Field Manuals** (*FM 21-76 / FM 3-05.70 Survival*, *FM 21-76-1 SERE*, *FM 4-25.11 First Aid*, *FM 3-25.26 Land Navigation*), *SAS Survival Handbook*, and *Deep Survival*.
  * **Epistolary Stories** — Letters, diaries, logs, and modern digital formats, highlighting **most of the New Testament** (21 of 27 books as one-sided correspondence), Virginia Moriconi's ***Simple Arithmetic***, *Dracula*, *The Screwtape Letters*, *Les Liaisons Dangereuses*, and *Frankenstein*.
  * **Scripts & Games** — How story craft shifts across **Screenplays** (with **Courier Prime** support), **Teleplays**, **Visual Novels** (Ren'Py / Twine), and **Video Games** (player agency, environmental storytelling, ludonarrative harmony, Ink).
  * **Constructed Languages, Neographies & Untranslatable Words** — Conlang craft via **Esperanto**, **Interslavic** (*Medžuslovjansky*), **Nadsat**, and **Klingon** (*tlhIngan Hol*), **Neographies** (**Shavian**, **Deseret**, and featural scripts like Tengwar/Hangul for fantasy & sci-fi), naming-language shortcuts, and 17 cool foreign words with no exact English equivalent (*saudade*, *komorebi*, *tsundoku*, *sobremesa*, *fernweh*, *schadenfreude*, *fremdschämen*, *sisu*, *hiraeth*, *toska*, *hygge*, and more).
  * **Food in Storytelling** — Academic & creator commentary (Thomas C. Foster, Roland Barthes, Claude Lévi-Strauss, Mikhail Bakhtin, Marcel Proust, Tim Hickson / *Hello Future Me*, Nakari Speardane, Studio Ghibli, George R. R. Martin, *Tasting History*, *Binging with Babish*, and *The Godfather* cookbook) on how meals humanise characters.
  * **Dealing with Writer's Block** — Practical, compassionate ways to unstick a stalled draft (zero drafts, rewinding 500 words, tiny targets, Hemingway's runway, switching mediums, and knowing when you just need rest).
  * **Interactive 78-Card Tarot Story Oracle** — 1-, 3-, 4-, and 5-card story-situation spreads with reversals, clipboard copy, and a searchable 78-card reference.
  * **Attributed Craft Books & Resources** — Crediting every author with links to **Amazon, Kindle, Audible, Spotify, Google Play Books**, and free public-domain editions.
* **10 Bundled Public-Domain Sample Projects** — One-click SQLite showcase templates (like Microsoft Office templates) updated with Food & Drink entries, fine-grained Locations & Sub-locations, and OCEAN character sheets:
  1. *Bartleby, the Scrivener* (Herman Melville)
  2. *Book of Esther / מגילת אסתר* (Tanakh — Westminster Leningrad Codex, Hebrew RTL + optional Purim Hamantaschen recipe)
  3. *Kalīla wa-Dimna / كليلة ودمنة* (Ibn al-Muqaffaʿ, Arabic RTL)
  4. *Dracula (1897 Journal Edition)* (Bram Stoker)
  5. *Carmilla* (J. Sheridan Le Fanu)
  6. *Macbeth* (William Shakespeare)
  7. *The Gospel of Matthew (WEB)* (World English Bible)
  8. *The Aeneid* (Virgil, trans. John Dryden)
  9. *The Gift of the Magi* (O. Henry — compact moral-fable & situational-irony classic)
  10. *The Monkey's Paw* (W. W. Jacobs — Faustian Bargain gothic horror classic)

#### Languages, Themes, Importers & Tools
* **21 Fully Translated UI Languages (including Full RTL Support)** — Arabic, Czech, Dutch, English (UK & US), Esperanto, Farsi, French, German, Hebrew, Hungarian, Italian, Polish, Portuguese (Brazil & Portugal), Russian, Serbian, Slovenian, Spanish, Turkish, and Ukrainian—all with `Native Endonym (English Name)` dropdown labels and full LTR/RTL UI & per-project editor direction.
* **7 Colour Schemes** — Classic, Dark, Dark High-Contrast, the official free **Dracula** and **Alucard** palettes from [draculatheme.com/spec](https://draculatheme.com/spec) (consider supporting them via [Dracula Pro](https://draculatheme.com/pro)), plus Ethan Schoonover’s **Solarized Light** and **Solarized Dark** ([ethanschoonover.com/solarized](https://ethanschoonover.com/solarized/)).
* **20 Editor Fonts (11 Bundled Offline + 9 System Fonts + Live Settings Preview)** — Offline embedded WOFF2 fonts: **Andika**, **Baskerville**, **Cascadia Mono**, **Courier Prime**, **EB Garamond**, **Garamontio**, **Literata**, **Palatino**, **Roboto**, **Source Serif 4**, and **Ubuntu**; plus clearly labelled system fonts (**Arial**, **Bookerly**, **Courier**, **Georgia**, **Helvetica / Helvetica Neue (macOS system font)**, **Iowan Old Style (macOS system font)**, **Segoe UI Variable (Windows system font)**, **Sitka (Windows system font)**, and **Times New Roman**) with matching `.docx` export names.
* **Importers & Exporters** — Import existing bibisco SQLite (`.bibisco2`), Microsoft Word (`.docx`), LibreOffice OpenDocument (`.odt`), Apple Pages (`.pages`), and Scrivener (`.scriv`). Export manuscripts & story bibles to `.docx`, Markdown (`.md`), plain text (`.txt`), and portable `.bibisgo` / `.bibisco2` ZIP archives.
* **Optional Vim Keybindings** in the text editor (disabled by default in Settings—haven't tested it myself as I am too lazy to learn `vim`, but power users love it!).
* **Find & Replace with Regex** — Tag-safe Go RE2 project-wide search & replace with automatic pre-replace backups and a built-in Regex 101 guide. *(I am not keen on paywalling this since text-processing tools like `grep` are over 50 years old!)*
* **Analysis Mode** — Pure-Go SVG chapter-length charts and character/location/POV/strand distribution matrices *(included from the start and I really like it)*.
* **Browser Favicon** & **Support Banner** linking to the original bibisco Commercial Edition and my [PayPal.me](https://paypal.me/HalMotley).

---

## Upstream bibisco Feature Parity

Original bibisco Community Edition vs. Supporters Edition checklist (respecting upstream's paid product):

| Feature | Status in Bibis-go |
| :--- | :---: |
| Unlimited projects | ✅ |
| Premise, fabula, setting, storylines (strands) | ✅ |
| Character interviews & arcs (+ OCEAN Big Five) | ✅ |
| Locations (+ fine-grained attributes & sub-locations) | ✅ |
| Chapters, scenes, revisions & scene tags | ✅ |
| Import draft (`.docx`, `.odt`, `.pages`, `.scriv`, `.bibisco2`) | ✅ |
| Export (`.docx`, `.md`, `.txt`, `.bibisgo` / `.bibisco2` archive) | ✅ *(PDF export planned for parity)* |
| Automatic backups | ✅ |
| Find & Replace with Regex *(Supporters Edition upstream)* | ✅ |
| Analysis charts & distribution matrices *(Supporters Edition upstream)* | ✅ |
| Mind maps, Timeline, Novel outline, Groups, Unlimited notes, Objects, Custom questions, Prologue/epilogue/parts, Move scenes between chapters, Sequel creation, Distraction-free mode, Inline images/comments/footnotes, Reading mode, Writing goals, Revision comparison, Duplicate elements, KDP/EPUB export, Additional fonts *(Supporters Edition only)* | ❌ *(intentionally left to upstream)* |

---

## Planned Features (Roadmap)

I don't want to encroach on the original's paid feature set as the original developer didn't have to open-source the tool under GPLv3. Instead, Bibis-go focuses on Community Edition parity, community issues/PRs, and unique new ideas that don't encroach on the Supporters Edition.

*(Personally, I believe finished books should be typeset manually using Affinity Publisher or Adobe InDesign—and my bespoke tool `ebookbuild` for EPUBs—though basic PDF export is still on the list for Community Edition parity!)*

### Up Next
* **PDF Export** — Needed for original Community Edition feature parity (`pdf`, `docx`, `txt`, archive) despite my personal preference for manual typesetting.
* Separate **Spanish (Castilian)** and **Spanish (Latin American)** UI localisations.
* Additional UI languages: **Greek** and Balkan languages (**Albanian**, **Croatian**).
* **Migrate Default EB Garamond Projects to Garamontio** — Both **Garamontio** and **EB Garamond** are now bundled as WOFF2s; automatic migration for imported projects is still planned.
* **Per-editor font selector** in addition to the universal default font.
* Importers for **Microsoft Word 1997–2003 (`.doc`)**, **Rich Text Format (`.rtf`)**, and **LyX / LaTeX** files.
* **Built-in dictionary definitions** and a custom per-project (or global) glossary using a free dictionary source.
* **Toggleable internal hyperlinks** (jump directly from a chapter mention to a Location, Character, or Food record—hidden when exported).
* **Random name generator** with curated male/female/regional name lists.

### Rejected Features (For Now)
Unless otherwise noted, these are set aside because they overlap with paid features and I don't want to encroach on the upstream paid product:
* Duolingo-style daily streak system to bully me into writing 😉
* Export Timeline/Events to `.ical` format for Outlook / Gmail / Apple Calendar
* Preview mode inspired by Kindle and Google Play Books

---

## Upstream Pull Requests & Issues Tracked

Community ideas from [andreafeccomandi/bibisco](https://github.com/andreafeccomandi/bibisco):

### Pull Requests
* [x] **Removed countdown from cancel button** by MichaelNZ85 ([#377](https://github.com/andreafeccomandi/bibisco/pull/377)) — No 10-second nag-screen countdown in Bibis-go.

### Issues
* [x] **Scrivener Project import** by ianwill93 ([#328](https://github.com/andreafeccomandi/bibisco/issues/328))
* [x] **Request for Hungarian translation / Contribution** by Waldraun ([#398](https://github.com/andreafeccomandi/bibisco/issues/398))
* [x] **Vim keybindings** by oliver9345 ([#344](https://github.com/andreafeccomandi/bibisco/issues/344))
* [x] **Add support for right-to-left languages (Arabic, Hebrew, Farsi)** by aviyam ([#365](https://github.com/andreafeccomandi/bibisco/issues/365))
* [ ] **Stats about active hours** by ripetti ([#379](https://github.com/andreafeccomandi/bibisco/issues/379))
* [ ] **Motivation system** by ripetti ([#380](https://github.com/andreafeccomandi/bibisco/issues/380))
* [ ] **[IDEA] Timeline/Event to `.ical`** by nitatemic ([#310](https://github.com/andreafeccomandi/bibisco/issues/310))
* [ ] **Nested Bulleted List & HTML Code-View** by vabaimova ([#259](https://github.com/andreafeccomandi/bibisco/issues/259))

---

## Support

Please support the original full version of **bibisco** at [bibisco.com](https://bibisco.com/)—the licence is a single payment of GBP £59 (CAD $109, USD $69, EUR €69) for 2 years of updates. Andrea Feccomandi also writes a Substack called [*Notes on Writing a Novel*](https://bibisco.substack.com/).

Also, if Go + Wails really is better, I am happy for this project to be used by Andrea Feccomandi in a closed-source manner (as long as I get credit).

If you're enjoying **Bibis-go**, you can also support my fork via [PayPal.me/HalMotley](https://paypal.me/HalMotley).

## Licensing

As a derivative project of the original bibisco, Bibis-go inherits the strong copyleft **GNU General Public License v3**.

See [LICENCE.md](LICENCE.md) for more information *(Markdown format courtesy of [IQAndreas/markdown-licenses](https://github.com/IQAndreas/markdown-licenses/blob/master/gnu-gpl-v3.0.md))*.

## Contributions

This is a hobby project for me, so I don't plan on a formal agreement for contributions. Bug reports, translation fixes, and pull requests are welcome!
