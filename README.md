# Bibis-go

*Bibis-go* is an experimental fork of the free bibisco Community Edition to port the app from the Electron framework to the Go programming language with Wails, so I can learn how to make complex apps in Go using Google Gemini.

The goal of making a more lightweight application that uses substantially less system resources than the original bibisco which uses the Electron framework.

## Current status

We are at v0.1! Testing can be easily carried out via WSL (or an actual Bash/zsh terminal on GNU/Linux or macOS, respectively) using this command, then taking the localhost address to your web browser of choice: `go run ./cmd/bibisgo-web`

The goal is to reach original Community Edition feature parity and expand upon it with new ideas.

## Planned features

Original bibisco Community Edition feature list as per the website:

* Unlimited projects ✅
* Premise, fabula, setting, storylines ✅
* Character interviews ✅
* Locations ✅
* Chapters and scenes ✅
* Import your draft (DOCX, ODT) ✅
* Export (pdf, docx, txt, archive) ✅
* Automatic backups ✅
* Analysis (Supporters Edition only)
* Mind maps (Supporters Edition only)
* Timeline (Supporters Edition only)
* Novel outline (Supporters Edition only)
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

I don't want to encroach on the original's feature set as the original developer didn't have to open-source the tool under GPLv3. However, I will look at the issues, pull requests, and any rejected planned features.

I do want find and replace with regular expressions, so I'll test for that. Maybe ideas from Scrivener, Scapple, OneNote, and other organisation tools.

I am uninterested in automatic PDF/EPUB export, as I believe books should be typeset manually using Affinity Publisher (or Adobe InDesign) and my bespoke tool `ebookbuild`, respectively.

### Pull requests
https://github.com/andreafeccomandi/bibisco/pulls

* **removed countdown from cancel button** by MichaelNZ85 (https://github.com/andreafeccomandi/bibisco/pull/377) - "The ten-second countdown on the nag screen is extremely petty and annoying. More users will be willing to use the product if this is removed. Therefore I have removed it"

### Issues
https://github.com/andreafeccomandi/bibisco/issues

There are 100 open issues right now that are full of ideas:

* **Scrivener Project import** by ianwill93 (https://github.com/andreafeccomandi/bibisco/issues/328) - "I think it'd be nice for Scrivener users to be able to use a Linux optimized app instead of relying on Wine hacks to get new updates working. If Bibisco had this (even behind the Supporter edition), I think it'd encourage migration from writers like myself."

## Support

Please support the original full-version of bibisco, the licence is a single payment of just GBP£59 (CAD$109, USD$69, EUR€69) for 2 years of updates.

Also, if Go + Wails really is better then I am happy for this project to be used by the original developer Andrea Feccomandi in a closed-source manner (as long as I get credit).

Andrea Feccomandi has a Substack called *Notes on Writing a Novel*: https://bibisco.substack.com/

## Licencing

As a derivative project of the original bibisco, Bibis-go inherits the strong copyleft GNU General Public License v3. 

See LICENSE.md for more information. The Markdown format is courtesy of: https://github.com/IQAndreas/markdown-licenses/blob/master/gnu-gpl-v3.0.md

## Contributions

This is a hobby project for me so I don't plan on a formal agreement for contributions. 