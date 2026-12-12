# Bibis-go

*Bibis-go* is an experimental fork of the free bibisco Community Edition to port the app from the Electron framework to the Go programming language with Wails, so I can learn how to make complex apps in Go using Google Gemini and Antigravity.

The goal is to make a lightweight application that uses substantially less system resources than the original bibisco which uses the Electron framework. Ironically, I only became aware of bibisco because of the demonstration gallery on the Electron framework website: https://www.electronjs.org/apps

## Current status

We are at v0.1! Testing can be easily carried out via WSL (or an actual Bash/zsh terminal on GNU/Linux or macOS, respectively) using this command, then taking the localhost address to your web browser of choice: `go run ./cmd/bibisgo-web`

The goal is to reach original Community Edition feature parity and expand upon it with new ideas.

### What's new:

* Favicon in browser - the bibisco icon in the browser
* Import pre-existing bibisco SQLite (.bibisco2), Microsoft Word (.docx), LibreOffice OpenDocument (.odt), Apple Pages (.pages), and Scrivener (.scriv)
* Getting started - a Hal-proof guided tutorial mode
* 8 public-domain samples within a dedicated Sample Gallery (like how Microsoft Office has templates): Bartleby - the Scrivener, Book of Esther (Tanakh Hebrew RTL sample + optional Hamantaschen recipe), Book of Matthew WEB, Carmilla, Dracula, Kalīla wa-Dimna (Arabic RTL sample), Macbeth, The Aeneid
* Writing Tips & Storycraft Reference section: Extra Credits Myers-Briggs + OCEAN (Big Five) character psychology, Hero's Journey, Fool's Journey, Classical Unities & Aristotle's *Poetics*, Save the Cat! 15-beat sheet (with interactive word-count calculator) & 10 genres, Booker/Vonnegut story types, an interactive 78-card Tarot story-situation oracle, and curated craft resources
* OCEAN (Big Five) personality sliders, notes, and 5 dedicated OCEAN questions integrated into the main character Psychology questionnaire
* Dracula and Alucard colour schemes - the free ones on https://draculatheme.com/spec, but we recommend supporting them too by purchasing Dracula Pro
* Vim keybindings in text editor (disabled by default in Settings - haven't tested it as I am too lazy to learn `vim`)
* A wide selection of 21 fully translated UI languages (including Right-to-Left languages in the UI and in projects) - Arabic, Czech, Dutch, English (UK & US), Esperanto, Farsi, French, German, Hebrew, Hungarian, Italian, Polish, Portuguese (Brazil & Portugal), Russian, Serbian, Slovenian, Spanish, Turkish, and Ukrainian
* Support banner - support the original bibisico Commercial Edition and my PayPal.me link: https://paypal.me/HalMotley
* (Premium) Find and replace with support for regular expressions (i.e. regex). I am not keen on paywalling this since text processing tools like `grep` are over 50 years old
* (Premium) Analysis mode (since Antigravity included this by default and I like it)

## Current known bugs
Needs more testing, please report issues

* ~~Multiple languages including Dutch and Turkish still not applying universally once selected~~ ✅ Fixed (all 21 UI locales now have 100% UI key coverage, plus Hungarian added to UI Languages)
* ~~Saving the Location field should update on the page without existing the record and re-opening it~~ ✅ Fixed (live HTMX out-of-band swap updates Location, Secondary Character, and Strand headings, page title, and autocomplete datalists immediately on save)

## Original features

Original bibisco Community Edition feature list as per the website:

* Unlimited projects ✅
* Premise, fabula, setting, storylines ✅
* Character interviews ✅
* Locations ✅
* Chapters and scenes ✅
* Import your draft (DOCX, ODT) ✅
* Export (pdf, docx, txt, archive) ✅
* Automatic backups ✅
* Analysis (Supporters Edition only) ❌
* Mind maps (Supporters Edition only) ❌
* Timeline (Supporters Edition only) ❌
* Novel outline (Supporters Edition only) ❌
* Groups (Supporters Edition Only) ❌
* Unlimited notes (Supporters Edition Only) ❌
* Objects (magic wand, gun, treasure map..) (Supporters Edition Only) ❌
* Profile picture for characters, places and objects (Supporters Edition Only) ❌
* Custom questions for characters and locations (Supporters Edition Only) ❌
* Prologue, epilogue and parts (Supporters Edition Only) ❌
* Chapters: move scenes to another chapter (Supporters Edition Only) ❌
* Search, Find/replace (Supporters Edition Only) ❌
* Sequel creation (Supporters Edition Only) ❌
* Distraction free mode (Supporters Edition Only) ❌
* Insert images into the text, comments, footnotes (Supporters Edition Only) ❌
* Novel reading mode (Supporters Edition Only) ❌
* Writing goals (Supporters Edition Only) ❌
* Revision comparison (Supporters Edition Only) ❌
* Duplicate projects, chapters, scenes and elements (Supporters Edition Only) ❌
* Export as manuscript, print book (KDP) and ebook (EPUB) (Supporters Edition Only) ❌
* Additional fonts (Supporters Edition Only) ❌

## Planned features

I don't want to encroach on the original's feature set as the original developer didn't have to open-source the tool under GPLv3. However, I will look at the issues, pull requests, and any rejected planned features.

I do want find and replace with regular expressions, so I'll test for that. Maybe ideas from Scrivener, Scapple, OneNote, and other organisation tools. I disagree with Andrea's decision to payment find and replace (after all, `grep` is 53 year old UNIX command!).

I am uninterested in automatic PDF/EPUB export, as I believe books should be typeset manually using Affinity Publisher (or Adobe InDesign) and my bespoke tool `ebookbuild`, respectively.

I am too impatient for `vim`, but I appreciate that power users love them.

### For my next Antigravity run

* Fine-grained Location attributes as I don't like there's just 4 text boxes for Location Name, City, State / Region, and Nation:
    * address
    * post code/zip code
    * telephone number (with US-supported 555 and the UK fictional phone number ranges)
    * geographic co-ordinates with an icon which opens in Google Maps
    * what3words (for real-life locations) with an icon which opens in what3words
    * building purpose
    * interior or exterior
* Sub-locations? Something more elegant for managing stories with a lot of locations with a hierarchy to them
* Need to show a red asterisk for mandatory fields
* On the language dropdown - native endonym (name of language in selected language)
* Spanish (Castilian) and Spanish (Latin American) with localisation for both individually
* Hungarian, Greek and the Balkan languages (Albanian, Croatian, Serbian)
* Section on the left for an opinionated selection of Novelwriting Resources and other tools with links to websites, Amazon/Audible/Google Play Books lists, etc. - Bookfox, Google Docs, Google Keep, Kindlepreneur, Overleaf, Scrivener, Scapple, How to Write An Awesome Novel by Rick Wood, How to Write a Novel Using the Snowflake Method, How to Write an Explosive Scene using the Snowflake Method, Save the Cat (a bunch of these), On Writing, What I Talk About When I Talk About Running,

### And for the Antigravity run after

* Fonts - replace EB Garamond with Garamontio (whilst moving the imported projects to it) and add some additional fonts: Andika, Bookerly (if on system), Cascadia Mono, Helvetica (if on system), Helvetica Neue (if on system), Iowan Old Style (if on system), Literata, Roboto, Segoe UI Variable (if on system), Sitka (if on system), Source Serif 4
* Move the font selector to the editor in addition to the universal default font.
* Importers for Microsoft Word 1999-2003 (.doc), Rich Text Format (.rtf), and LyX / LaTeX files
* Built-in dictionary definitions for words and a custom per-project (or even global) glossary using a free dictionary source
* Internal hyperlink system where you can jump around, say a Location is mentioned in the Chapter and you can link to it. It's toggeable and doesn't show when exported.
* Random name generator with a list of male and female names
* Other records, including recipes

## Rejected features (for now)

Unless otherwise noted, these are rejected as they are paid features and I don't want to encroach on the upstream's paid product. I do, however, disagree with the idea that find and replace should be paywalled:

* I like a daily streak system like Duolingo to bully into writing 😉
* Export the Timeline/Events to iCal format making them visible in just about any e-mail calendar (Outlook, Gmail, etc.)
* Preview mode - you can just read your novel like a book with preview inspired by Kindle and Google Play Books

## Pull requests
https://github.com/andreafeccomandi/bibisco/pulls

* [x] **removed countdown from cancel button** by MichaelNZ85 (https://github.com/andreafeccomandi/bibisco/pull/377) - "The ten-second countdown on the nag screen is extremely petty and annoying. More users will be willing to use the product if this is removed. Therefore I have removed it"

### Issues
https://github.com/andreafeccomandi/bibisco/issues

There are 100 open issues right now that are full of ideas:

* [x] **Scrivener Project import** by ianwill93 (https://github.com/andreafeccomandi/bibisco/issues/328) - "I think it'd be nice for Scrivener users to be able to use a Linux optimized app instead of relying on Wine hacks to get new updates working. If Bibisco had this (even behind the Supporter edition), I think it'd encourage migration from writers like myself."
* [x] **Request for Hungarian translation / Contribution** by Waldraun (https://github.com/andreafeccomandi/bibisco/issues/398) - "Hi, I would like to contribute to bibisco by creating a Hungarian translation for the user interface. Could you please guide me on how to get started? Which repository or specific file (e.g., a JSON or properties file) should I use as a base template for the translation? Thank you for this great software!"
* [] **Stats about active hours** (https://github.com/andreafeccomandi/bibisco/issues/379) by 
ripetti - "An idea: bibisco would be able to create stats about most active working ours not only days of weeks and dates. It would be interesting."
* [] **Motivation system** (https://github.com/andreafeccomandi/bibisco/issues/380) by ripetti
- "An idea: Bibisco would motivate authors to write more. For instance show stars over dates based on planned word count has been achived or not. One-two-three stars. Also: Show a statistic about percentages of planned and realised written words. More also: Bibisco would send mails (or push messages whatever) to indicate to write daily word count Maybe I'm not the only one who has difficulty with starting to write day by day 😊"
* [x] **Vim keybindings** (https://github.com/andreafeccomandi/bibisco/issues/344) by oliver9345
- "The ability to set the text editor to have the basic vim keybindings would be nice."
* [] **[IDEA] Timeline/Event to .ical** (https://github.com/andreafeccomandi/bibisco/issues/310) by nitatemic - "I like to put my story timeline in a calendar (Google Calendar or Apple Calendar style) to better situate myself in the story. So it might be nice to have a button to export an event (or the whole timeline) into an .ical file that can be imported into a calendar. Not sure if this is useful for many people, but here is an idea I had."
* [] **Nested Bulleted List** (https://github.com/andreafeccomandi/bibisco/issues/259) by vabaimova -
    * "Currently in a text editor box you can only do one level of bullets and I would love to be able to do nested bullets like this: * top level thing * next level thing * another level This particular format helps me to figure stuff out and would be especially useful for planning out story elements. Right now the only way to achieve this is to create the nested list in another text editor and then copy it into Bibisco but that makes it super inconvenient."
    * "Yeah, I stumbled over that as well. It would be helpful to have more structure in it. Additional, for that might be a bit easier to develop, might be a "Code-View". I guess that Bibisco runs on a WYSIWYG-Editor for HTML, so accessing the code directly could give some workaround and might enable some other, more special things not everybody would need. Thinking of c&p of other html-based tools, screen writing programs, etc."
* [x] **Request: add support for right to left languages (Arabic, Hebrew, Farsi)** (https://github.com/andreafeccomandi/bibisco/issues/365) by aviyam - "Would appreciate support for right to left languages. I am willing to work on the Hebrew translation to support it."


The only level change I've found that works in Bibisco is when you copy in a nested list from elsewhere and you can press Enter multiple times to unindent, but nothing else."

## Support

Please support the original full-version of bibisco, the licence is a single payment of just GBP£59 (CAD$109, USD$69, EUR€69) for 2 years of updates.

Also, if Go + Wails really is better then I am happy for this project to be used by the original developer Andrea Feccomandi in a closed-source manner (as long as I get credit).

Andrea Feccomandi has a Substack called *Notes on Writing a Novel*: https://bibisco.substack.com/

## Licencing

As a derivative project of the original bibisco, Bibis-go inherits the strong copyleft GNU General Public License v3. 

See LICENSE.md for more information. The Markdown format is courtesy of: https://github.com/IQAndreas/markdown-licenses/blob/master/gnu-gpl-v3.0.md

## Contributions

This is a hobby project for me so I don't plan on a formal agreement for contributions. 