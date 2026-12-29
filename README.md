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
* **Sections Manager (`/sections`)** — Group chapters into **Parts, Acts, Books, or Front/Back Matter** with subtitles/epigraphs, structural notes, drag-and-drop ordering, safe non-destructive deletion (deleting a section simply unassigns its chapters), quick assignment from both `/sections` and individual chapter pages, and automatic Part/Section divider headings in manuscript exports.
* **OCEAN (Big Five) Personality Profiles** — Interactive 0–100 trait sliders, trait notes, visual character-sheet bars, and 5 dedicated OCEAN questions integrated directly into the Main Character Psychology questionnaire (plus Project Explorer and Story Bible export).
* **Fine-Grained Locations & Hierarchical Sub-locations** — Street address, post/ZIP code, telephone number (with one-click **US fictional `555-01xx`** and **UK Ofcom drama number** helpers), geographic co-ordinates (with a clickable **Google Maps** icon), **what3words** (with a clickable `///` icon), building purpose, Interior/Exterior setting type, and nested sub-location trees.
* **Food & Drink Section** — Define dishes, drinks, banquets, sensory notes, story significance, and optional recipes directly inside your novel (integrated into the Project Dashboard, Project Explorer drawer, FTS5 search, and Story Bible exports).
* **Getting Started Guided Tour** — A Hal-proof, non-blocking interactive tutorial mode.
* **Red Asterisks (`*`) for Mandatory Fields & Inline `(?)` Help Tooltips** across creation and editing forms (explaining Post/ZIP Codes, what3words, US `555` / UK Ofcom drama phone numbers, coordinates, scene POV/Strands, and settings).

#### Writer’s Encyclopaedia & Bundled Sample Gallery
* **Writer’s Encyclopaedia (`/writing-tips` or `/encyclopaedia`)** — Searchable, categorised 46-article craft reference organised into 6 collapsible categories (with live full-text search, Previous/Next browsing, and humanised prose):
  * **Story Structure & Arcs:** **Hero’s Journey** & **Fool’s Journey** (including how they pair for different protagonist types + *Persona* Tarot storytelling), **Aristotle’s *Poetics*, Classical Unities & Chekhov’s Gun**, **Save the Cat!** (15-beat Word-Count Calculator + St. John of the Cross’s *Dark Night of the Soul* poem, 10 genres incl. *Aladdin* as original *Out of the Bottle*, **“Bottle Fleece”** hybrid case study (incl. Blake Snyder’s critique of why the 2003 *Cat in the Hat* film misfired as a chase), *Harry Potter* rotating StC genres from its *Golden Fleece* spine—incl. *Chamber of Secrets* as a *Whydunit*, **Blake Snyder’s Ironclad / Immutable Rules of Screenwriting**, Hero vs. Villain Clash Builder), **Snowflake Method & Pantsing** (Randy Ingermanson—incl. *Writing Fiction For Dummies*—& Stephen King), **Types of Story** (Booker, Vonnegut, Aesop’s Fables, Faustian Bargain, 6 Conflicts, & **Parody vs. Pastiche**), **Epistolary Stories** (New Testament, *Simple Arithmetic*, *Dracula*, *Screwtape Letters*, *We Need to Talk About Kevin*), and **Scripts & Games** (Screenplays, Teleplays, Visual Novels, Video Games).
  * **Character, Mind & Debate:** **MBTI (Extra Credits), OCEAN, Maslow’s Hierarchy of Needs** (6 tiers incl. **Self-Transcendence**), **Flow Psychology** (Csikszentmihalyi + **Daniel Pink’s *Drive*** & his TED Talk *The Puzzle of Motivation*) & **Classic Psychology Pioneers** (**Freud**, **Jung**, **Adler**, **Erikson**, **Pavlov/Skinner**, & **Viktor Frankl**), **6 Stages of Grief** (Kübler-Ross & Kessler) & **Learning 101** (debunked VAK learning styles + “learning by doing”), **Romance, Love & Infatuation** (7 Greek loves, limerence, *Romancing the Beat*, Hallmark Formula, Rollo Tomassi’s plate spinning & Preventative Medicine), and **Philosophy, Logic, Behavioural Economics & Paradoxes** (**Real Philosophy 101**: **Plato** [Forms, Cave, Tripartite Soul], **Aristotle** [**Telos**, Four Causes, Golden Mean], Stoics/Epicureans/Cynics, **Greek philosophy vocabulary** [*telos, logos, ethos, pathos, kairos, eudaimonia, arete, phronesis, techne, praxis, aporia, ataraxia, hubris*], **Non-Greek philosophy traditions** [Confucianism, Daoism/*wu wei*, Legalism, Hindu *dharma*/*karma*, Buddhism, Jain *anekantavada*, Islamic *falsafa*—Ibn Sina/Al-Ghazali/Ibn Rushd/Ibn Khaldun, Maimonides, Spinoza, African ***Ubuntu***, Japanese *wabi-sabi*/*mono no aware*, Descartes, Hume, Kant, Kierkegaard, Nietzsche, Camus], **Occam’s Razor** & Hanlon/Hitchens/Sagan/Hume’s Guillotine, **Formal Logic** [Deduction/Induction/Abduction, Modus Ponens/Tollens, **George Boole**’s Boolean Algebra, **Bertrand Russell**’s *Principia Mathematica*/Russell’s Paradox/Teapot, & Gödel], logical fallacies + `yourlogicalfallacyis.com`, cognitive biases + `yourbias.is`, **20 extra fallacies & biases beyond those two posters** incl. **Non Sequitur**, **Motte-and-Bailey**, **Kafkatrap**, **Familiarity Bias / Mere-Exposure Effect**, **Normalcy Bias** & **Halo/Horn Effects**, **Nudge Theory** & **Paradox of Choice**, classic **Paradoxes** incl. **Ship of Theseus & Locke’s Socks**, Socratic method, the **Talmud** as a giant book of debate, **Devil’s Advocate & Steelmanning**, Stefan Molyneux’s *The Art of the Argument*, and Burden of Proof).
  * **Worldbuilding & Language:** **Verisimilitude** (including **Typography & Anachronisms** and the “Tiffany Problem”), **General Worldbuilding Introduction, Sci-Fi (“What If?” Hypothetical Question & *Novum*), The Habitable Zone (Goldilocks Zone)** (Iceberg Principle, Top-Down vs. Bottom-Up, Hard vs. Soft & Sanderson’s Laws, Geography → Culture Ripple Chain, Three-Order Consequence Ladder, **O-B-A-F-G-K-M star classes** incl. K-dwarf “superhabitable” worlds & M-dwarf tidally locked twilight rings, magnetospheres, subsurface ocean moons Europa/Enceladus & Galactic Habitable Zone), **The Uncanny Valley**, & **Asimov’s Laws of Robotics (0th–3rd), The Turing Test, Chinese Room & AI / AGI / ASI**, **Conlangs, Neographies, Phonology & Untranslatable Words** (Esperanto, Interslavic, Nadsat, Klingon, Shavian, Deseret, **George Bernard Shaw** on phonology, 18 untranslatable/loan words incl. *schadenfreude* & *tchotchke*), **Naming, Russification, East Asian Scripts & Toponyms** (Russifying/Esperantising using real **Cyrillic**—e.g. *Salopgrad / Салопград* = Shrewsbury, *Salopgrad Oblast / Салопградская область* = Shropshire, *nyet / нет*, *krovi / кровь / крови*, *ushanka / ушанка*, *telnyashka / тельняшка*, *tsatska / цацка*, *dedushka / дедушка* & *Baba Yaga*, *Velikobritaniya / Великобритания*, *gopnik / гопник*, *blini / блины*, *Spartak / Спартак*, *pidor / пидор*, **Soviet & Communist terminology** incl. *tovarishch / товарищ*, *apparatchik*, *nomenklatura*, *kommunalka*, *blat*, *samizdat*, *glasnost*, **Why Slavic scripts split along Orthodox [Cyrillic] vs. Catholic [Latin] lines**, **Esperanto Placenames** [*Britio*, *Usono*, *Novjorko*, *Novhaveno*, *Verda Valo*], Russian patronyms, Hanzi/Kanji/Hanja, Japanese wordplay & Hiragana/Katakana, toponyms), **Food in Storytelling** (plus **types of dining**—fast food, cereal cafés, **ethnic bakeries** incl. Brick Lane’s 24-hour Jewish **beigel shops**, **Silver Service**—**US regional cuisine**, **Michelin Stars**, **“Companion” = to break bread with**, & **Paul Couchman — *The Regency Chef*** [1830s recipes & Regency dining]), **Nightlife, Bars, Clubs, Cocktails & Diners** (dive bars, cocktail bars/speakeasies, wine bars, sports bars & UK pubs, nightclubs, 24-hour diners, authentic bar ordering lingo & classic cocktails, **bar & pub games**—pool, snooker, darts & shuffleboard—smoking-area/closing-time mechanics & *Casablanca*/*Goodfellas*/*Nighthawks* case studies), **Alcohol, Spirits, Prohibition & Laws** (**ethanol** fermentation/distillation & **ABV vs. Proof**, **Mead → Beer/Cider → Wine/Fortified → Spirits/Liquor**, **1920–33 Prohibition & Speakeasies**, US **liquor stores / dry counties** incl. **Lynchburg, TN [Jack Daniel’s]** / ABC states, Nordic monopolies, and **UK On-Licences vs. Off-Licences**), **Using the Bible (copyright & translation equivalence), Everyday Biblical Speech, Words & Idioms (WEB)** (incl. *Philistine*, *shibboleth*, *Babel*, *Armageddon*, *manna*, *behemoth/leviathan*, *the writing is on the wall*, *goodbye* [“God be with ye”], *companion* [break bread with], *scapegoat*, *go the extra mile*, *wash my hands of it*, *feet of clay*, *eleventh hour*, & more), **Qabbalah & Qliphoth** (including **Ayin / Ain Sof / Ain Sof Aur**, all 10 Sephiroth ↔ 10 Qliphoth shadow shells, all 22 paths, Hebrew letters, **Tarot & Astrology** correspondences, a theme-aware inline **Tree of Life SVG diagram**, and ***Persona*** & ***BioShock***—3 games + prequel novel *BioShock: Rapture*—case studies), and **Cults, Sects & Religion** (Steven Hassan’s **BITE Model**, love-bombing & recruitment arcs, historical/fictional cult blueprints, and building realistic fictional religions—polytheism, folk faith, rituals & schisms).
  * **Genre Craft & Deep Dives:** **Dystopia, Rebellion, *Fight Club* & *Atlas Shrugged*** (Burgess’s 21-chapter rule, 6 dystopian blueprints, Palahniuk, **Saul Alinsky’s *Rules for Radicals***, and **Ayn Rand’s *Atlas Shrugged***—Objectivism, “Who is John Galt?”, Galt’s Gulch, Rearden Metal, didacticism craft lessons & its direct *BioShock* legacy), **Politics, Ideologies & Systems** (**Political Compass**, **Overton Window**, **Oikophobia**, **Anarcho-Tyranny**, **Decadence**, **Linear vs. Cyclical History**—Spengler’s *Decline of the West*, Fukuyama’s *End of History*, Strauss & Howe’s *Fourth Turning*, **Peter Turchin’s Cliodynamics & Structural-Demographic Theory** [*Secular Cycles*, *Ages of Discord*, *End Times*—Popular Immiseration, **Elite Overproduction & Counter-Elites**, Wealth Pump, *Asabiya*, & PSI], and **Sir John Bagot Glubb’s *The Fate of Empires*** [~250-year / Six Ages cycle]—primary ideological & geopolitical texts incl. *Communist Manifesto*/*Das Kapital*, Kropotkin’s *Conquest of Bread*, *Atlas Shrugged*, *Doctrine of Fascism*, *Mein Kampf*, Dugin’s *Foundations of Geopolitics*, **Orwell beyond *1984*** incl. *Animal Farm*, *Politics and the English Language* & ***Notes on Nationalism***, **Marxist Class Lenses [bourgeoisie/proletariat], Critical Theory, Kyriarchy & bell hooks** (incl. influence on Anita Sarkeesian), **Trotskyism → James Burnham’s *The Managerial Revolution* → Samuel T. Francis’s *Leviathan and Its Enemies***, **US & UK systems / First Past the Post**, and **Sharia** jurisprudence), **Scoundrels & Cons** (*Sneaky Pete*, social engineering, elicitation, low-tech hacking), **Crime, Mysteries & Whydunits** (Whodunnit vs. **Whydunit** vs. Howcatchem, **Agatha Christie** fair-play toolkit & case studies, ***The Curious Incident of the Dog in the Night-Time***, ***We Need to Talk About Kevin***, **Dan Brown’s symbolism & ticking-clock thriller formula**, **Classical Unities** pressure cooker, and **Swiss Cheese Model** in crime & investigations), **Noir, Hardboiled & Neo-Noir** (Nino Frank’s 1946 coinage, Cosy Whodunnit vs. Noir contrast, flawed anti-heroes, *femme fatale* & modern subversions, chiaroscuro atmosphere, fatalism, **Chandler**, **Hammett**, **Cain**, **Woolrich**, **Highsmith**, neo-noir/sunshine noir, tech-noir & Nordic noir), **OSINT & Open-Source Research** (what OSINT is, the 4-step cycle, geolocation/chronolocation, EXIF & Google Dorking, real platforms—**OSINT Framework**, **Bellingcat**, **Maltego**, **Shodan**, **Wayback Machine**, **ADS-B Exchange / Flightradar24**, **MarineTraffic**, **SunCalc**, **Companies House / SEC EDGAR**—and real case studies incl. MH17 & the Strava Heatmap leak), **Hacking & Infosec** (Cyber Kill Chain, all 14 MITRE ATT&CK® tactics, Diamond Model, Pyramid of Pain, **Blue/Red/Purple Teams & Pentesting**, **CIA & DAD Triads**, **Firewalls, SIEM, EDR & XDR**, **Crown Jewels** incl. file & database servers, **Phishing types**—spear phishing, whaling, vishing, smishing/quishing—the **STALL** inspection technique, the ***News of the World* voicemail phone-hacking scandal**, real **race-condition** & catastrophic failures like Therac-25, 2003 Northeast Blackout & Knight Capital, Threat Actors/APTs, OWASP Top 10, Endpoint Hardening, OT/IoT, `nmap` movie starography, Kali, Parrot, HTB, THM, Python/Go/Bash, Malware types), **Survival & Fieldcraft** (Rule of Threes, US Military FMs), **Radiation, Post-Apocalypse & Zombies** (**Becquerels**, **Grays/rads**, **Sieverts/rems** & **Roentgens**, Banana Equivalent Dose to LD₅₀/₆₀, contamination vs. irradiation, 7–10 fallout rule, **Geiger-Müller counters** [Townsend avalanche, CPM vs. µSv/h, dead-time saturation & personal dosimeters], **Post-Apocalyptic Fiction & *Metro 2033*** [Dmitry Glukhovsky’s Moscow Metro station city-states, military 5.45×39mm bullets as currency, fuel degradation & survival barter], and **Zombies in Fiction + Real-Life Biological “Zombies”** [Haitian *zonbi*, Romero, *28 Days Later*, *World War Z*, *The Last of Us*, plus *Ophiocordyceps unilateralis*, *Ampulex compressa* emerald cockroach wasp, *Leucochloridium paradoxum*, *Toxoplasma gondii*, horsehair worms, *Sacculina carcini*, *Entomophthora muscae*, **Rabies**, & **Prions / CWD**]), **Weapons & Combat Eras** (historical black powder, projectiles, swords, knives, historical shinobi/ninja gear), **Firearms Deep Dive** (types, components & cartridge anatomy, realistic silencers/suppressors & subsonic vs. supersonic physics, attachments/optics/muzzle devices, and muzzle flash/recoil), and **Gambling & Texas Hold’em**.
  * **Systems, Science & Models:** **Swiss Cheese Model** (chained disaster causation), **Unequal Worlds & Social Scaling** (Pareto 80/20, Price’s Law, **Dunbar’s Number [~150 & concentric layers]**, **Zipf’s Law**, **Benford’s Law**, **Miller’s Law [7 ± 2]**, **Rule of 72**, Laffer Curve, J/K Curves, Exponential vs. Logarithmic growth), **Golden & Silver Ratios, Fibonacci/Pell & ISO 216 Paper Sizes** (`φ ≈ 1.618`, `δₛ = 1 + √2`, `1 : √2` Lichtenberg halving across **A-, B- & C-Series** vs. US Letter & 5″ × 8″ trade paperbacks), & **Mathematical Constants & Magic Numbers** (`π/τ`, `e`, `e^{iπ} + 1 = 0`, `√2`, `c`, fine-structure `1/137`, Avogadro, Absolute Zero, nuclear magic numbers `2, 8, 20, 28, 50, 82, 126`, & narrative magic numbers `3, 7, 12, 21, 40`), **Airplanes: How They Actually Work** (four forces, aerofoils/stalls, pitch/roll/yaw, pressurisation, **aircraft classes**—jumbo/wide-body jets, narrow-body twinjets, regional carriers & turboprops + **remote bush hopping across Canada, Alaska & Australia** incl. floatplanes & RFDS—ATC squawk codes, **ATC relay & mandatory readbacks**, **Sterile Cockpit**, **Crew Resource Management**, takeoff checklists, **`V1` & `Rotate`**, **why planes crash**—mechanical/electrical failure, pilot error incl. **CFIT**, **Spatial Disorientation**, **stalling due to excessive pitch** & **fixation**, meteorological conditions incl. **icing**, microbursts & **hydroplaning**, **in-flight fire & the 90-second evacuation rule** incl. *British Airtours 28M* & *JAL 516*—plus **Crash Investigation**: **TCAS & mid-air collisions** [TA vs. RA, **Überlingen 2002**, Grand Canyon 1956, Charkhi Dadri 1996, Gol 1907], the **Four Corners** check—nose, tail & wingtips—recovering damaged **CVR / FDR** recorders with manufacturer labs, small planes lacking CVRs & primitive older FDRs, **30-day → 90-day ULB pingers** post-AF447/MH370, **NTSB / AAIB / ICAO Annex 13** site-access geopolitics incl. **MH17**, and citations to *Air Crash Investigation*, *Why Planes Crash*, *Seconds from Disaster*, *Air Crash Confidential*, **Greg Feith**, **John Cox**, British AAIB investigators & crash-detective books), **Chemistry, Formulas, NFPA 704 & Drug Laws** (**Periodic Table 101** with an inline trends/families SVG—**Dmitri Mendeleev**, electron & **valence shells**, **atomic radius**, **electronegativity**, **alkali / alkaline earth / transition metals**, **noble gases**, **radioactivity** [α/β/γ & Cherenkov blue], and the **Island of Stability**—plus molecular vs. skeletal formulas with an inline **Aspirin SVG diagram**, inline **NFPA 704 Fire Diamond SVG**, chirality/toxicology, ***Breaking Bad*** storytelling & reality checks, and **US CSA Schedules I–V** vs. **UK Misuse of Drugs Act Classes A/B/C**), **Hiring, ATS, Contracting & Work** (**Applicant Tracking Systems** [Workday, Greenhouse, Lever, knockout filters, parsing traps & ghost jobs], **Recruiters** [In-House TA vs. Contingency Agency 15–25% commission & RTR vs. Retained Executive Search], **Contracting** [US W-2 / 1099 / C2C permatemps vs. UK PAYE / PSC / **IR35 Inside vs. Outside**], and **US At-Will Employment** [49 states + Montana exception, **PIPs**, WARN Act, Severance/NDAs & COBRA leverage] vs. **UK/European statutory notice, Constructive Dismissal & Garden Leave**), and **Corporatisation & Bureaucracy** (**Parkinson’s Law** & Bike-Shedding, **The Peter Principle**, **Pournelle’s Iron Law of Bureaucracy**, **Goodhart’s Law** & Cobra Effect, **Brooks’s Law** & **Conway’s Law**, **Michels’s Iron Law of Oligarchy**, financialisation/private equity, Cory Doctorow’s **Enshittification**, CYA risk aversion, **James C. Scott’s *Seeing Like a State*** [*mētis* vs. legibility], **Max Weber’s “Iron Cage”** & Kafka, and **David Graeber’s 5 *Bullshit Jobs* archetypes**, with attributed source books).
  * **Process, Marketing & Tools:** **Prose Rules, Clichés & Story Editing** (**Elmore Leonard’s 10 Rules of Writing**, **Avoiding Clichés**, **Shawn Coyne’s *The Story Grid*** [Genre Five-Leaf Clover, Obligatory Scenes, Five Commandments, Foolscap Global Story Grid], **Rick Wood’s *How to Write an Awesome Novel***, **Shelley Weiner’s *Writing Your First Novel***, & a **Sentence Craft, Syntax & Punctuation Shelf**—Strunk & White, Joseph M. Williams’s *Style*, Stanley Fish, Constance Hale’s *Vex, Hex, Smash, Smooch* & *Sin and Syntax*, Benjamin Dreyer’s *Dreyer’s English*, Verlyn Klinkenborg, Lynne Truss, Fowler’s [Butterfield], R. L. Trask, John Gardner, Samuel R. Delany, & Elizabeth Benedict), **Dealing with Writer’s Block**, **Agile Novel Planning** (Theme → Epic → Story → Task → Subtask) & **ITIL 4 / ITIL v5 Seven Guiding Principles** (applied to writing as a project!), **Background Music (Downtempo & Chillwave — SomaFM Groove Salad, GTA IV’s *The Journey*, Odysseus Synthwave/Chillwave), Playlists & Spotify Codes**, **Book Marketing** (niching & Allan Dib’s *The 1-Page Marketing Plan*), **Publishing, Typesetting, E-Books & Audiobooks** (5″ × 8″ print typesetting in **Adobe InDesign**, **Affinity**, and **ArtCraft / DesignCraft**, hand-building **EPUB 2.0.1 vs. EPUB 3+**, **[Ebookbuild Studio](https://github.com/inferno986return/ebookbuild)** companion promotion—explaining why Bibis-go intentionally leaves native EPUB mastering to Ebookbuild Studio, **DRM / anti-DRM** & Amazon’s 2009 *1984* Kindle deletion, and the rise of **Audiobooks / Audible / ACX**), **Intellectual Property & Copyright** (Copyright vs. Patents vs. Trademarks, **Berne Convention** & copyright terms, **Public Domain** & **Creative Commons**, **Freedom of Panorama** incl. the Eiffel Tower lights, and **three UK perpetual exceptions**: **KJV 1611**, **Book of Common Prayer 1662**, & ***Peter Pan*** / Great Ormond Street Hospital), **Best of Audible** (standalone non-sponsored page of 15 personal end-to-end audiobook recommendations organised by genre & subgenre incl. Stefan Molyneux’s *The Art of the Argument*), **Interactive 78-Card Tarot Story Oracle**, and **Attributed Craft Books & Resources** (incl. Margaret Atwood’s *On Writers and Writing*, Randy Ingermanson’s *Writing Fiction For Dummies*, Philip Pullman’s *Daemon Voices*, and Erich Auerbach’s *Mimesis*).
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
* **Importers & Exporters** — Import existing bibisco SQLite (`.bibisco2`), Microsoft Word (`.docx`), LibreOffice OpenDocument (`.odt`), Apple Pages (`.pages`), and Scrivener (`.scriv`). Export manuscripts (including Section/Part dividers!) & story bibles to `.docx`, Markdown (`.md`), plain text (`.txt`), and portable `.bibisgo` / `.bibisco2` ZIP archives. *(Native EPUB export is deliberately omitted in favour of our companion GPLv3 project [**Ebookbuild Studio**](https://github.com/inferno986return/ebookbuild) for clean, `epubcheck`-validated EPUB 2.0.1 & 3.3 production!)*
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
