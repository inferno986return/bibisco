package sample

import (
	"bytes"
	"compress/gzip"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

//go:embed data/*.json.gz
var sampleDataFS embed.FS

// SampleInfo describes a bundled template/sample project displayed in the Samples gallery.
type SampleInfo struct {
	ID          string
	Title       string
	Author      string
	Category    string
	Badge       string
	Stats       string
	Description string
	Highlights  string
}

type rawSampleChapter struct {
	Title  string           `json:"title"`
	Scenes []rawSampleScene `json:"scenes"`
}

type rawSampleScene struct {
	Title string `json:"title"`
	HTML  string `json:"html"`
}

// Catalog returns all 10 bundled public-domain sample projects in gallery display order.
func Catalog() []SampleInfo {
	return []SampleInfo{
		{
			ID:          "bartleby",
			Title:       "Bartleby, the Scrivener",
			Author:      "Herman Melville (1853)",
			Category:    "Novella",
			Badge:       "Full Unabridged",
			Stats:       "6 Chapters · 13 Scenes · ~14k words",
			Description: "A Wall Street lawyer's placid world unravels when his pale new copyist politely replies, \"I would prefer not to.\"",
			Highlights:  "Full story bible, complete 9-section character sheets, 1st-person minor POV, Revision 2 demo, and Regex search.",
		},
		{
			ID:          "kalila",
			Title:       "كليلة ودمنة — Kalīla wa-Dimna",
			Author:      "عبد الله بن المقفع — Ibn al-Muqaffaʿ (c. 750 CE)",
			Category:    "Arabic Classic (RTL)",
			Badge:       "Arabic RTL Showcase",
			Stats:       "6 Chapters · 12 Scenes · العربية (RTL)",
			Description: "The celebrated classical Arabic collection of political fables and wisdom tales: the Lion and the Ox, Dimna's trial, the Ringdove, the Owls and Crows, the Monkey and Tortoise, and the Ascetic and Weasel.",
			Highlights:  "Full right-to-left Arabic prose, complete Arabic character sheets & interviews, Arabic locations, strands, and RTL editor/word-count testing.",
		},
		{
			ID:          "esther",
			Title:       "מגילת אסתר — Book of Esther (Tanakh)",
			Author:      "התנ״ך — Westminster Leningrad Codex (Public Domain)",
			Category:    "Hebrew Classic (RTL)",
			Badge:       "Hebrew RTL · 10 Chapters",
			Stats:       "10 Chapters (167 Verses) + Purim Recipe · עברית (RTL)",
			Description: "The complete vocalized Hebrew text of Megillat Esther from the Tanakh: court intrigue in Shushan, Esther's courage, Haman's reversal (v'nahafoch hu), plus an optional Hamantaschen recipe appendix!",
			Highlights:  "Full right-to-left Hebrew Scripture (WLC), complete Hebrew character sheets with OCEAN Big Five scores, Revision 2 demo, and Hebrew + English Hamantaschen recipe.",
		},
		{
			ID:          "dracula",
			Title:       "Dracula (1897 Journal Edition)",
			Author:      "Bram Stoker (1897)",
			Category:    "Epistolary Gothic",
			Badge:       "Multi-POV Showcase",
			Stats:       "6 Chapters · 14 Dated Entries",
			Description: "Jonathan Harker, Mina Murray, and Dr. Seward's dated 1897 journals from Castle Dracula to Whitby, Carfax Abbey, Varna, and Borgo Pass.",
			Highlights:  "Complete 9-section character sheets for 4 protagonists, multi-POV epistolary structure, Revision 2 demo, and Dracula & Alucard themes.",
		},
		{
			ID:          "carmilla",
			Title:       "Carmilla",
			Author:      "J. Sheridan Le Fanu (1872)",
			Category:    "Gothic Fiction",
			Badge:       "Full Unabridged",
			Stats:       "17 Chapters · ~28k words",
			Description: "Before Dracula, Le Fanu's atmospheric vampire novella set in a lonely Styrian schloss haunted by a mysterious nocturnal guest.",
			Highlights:  "Prologue + 16 chapters with complete character sheets, auto-tagged character & location matrices, and Gothic strands.",
		},
		{
			ID:          "macbeth",
			Title:       "Macbeth",
			Author:      "William Shakespeare (c. 1606)",
			Category:    "Stage Play",
			Badge:       "5 Acts · 28 Scenes",
			Stats:       "5 Acts · 28 Scenes · ~18k words",
			Description: "The Scottish play in full five-act dramatic structure: prophecy, regicide, vaulting ambition, and unraveling conscience.",
			Highlights:  "Acts as Chapters, Scenes as Scenes, complete character sheets for Macbeth, Lady Macbeth, Banquo & Macduff, and appearance tracking.",
		},
		{
			ID:          "matthew",
			Title:       "The Gospel of Matthew (WEB)",
			Author:      "World English Bible (Public Domain)",
			Category:    "Scripture",
			Badge:       "Full 28 Chapters",
			Stats:       "28 Chapters · ~24k words",
			Description: "Complete public-domain World English Bible text of the Gospel of Matthew with numbered verses and thematic narrative strands.",
			Highlights:  "28-chapter structure, complete character profiles, verse-level Regex search (e.g. \\b\\d+\\b), and geographic location tracking.",
		},
		{
			ID:          "aeneid",
			Title:       "The Aeneid",
			Author:      "Virgil (trans. John Dryden)",
			Category:    "Epic Poem",
			Badge:       "Full 12 Books",
			Stats:       "12 Books · ~110k words",
			Description: "Virgil's monumental Roman epic following Aeneas from the ashes of Troy through Carthage and the Underworld to Latium.",
			Highlights:  "Novel-length stress test (~110,000 words) with complete character sheets, fast SQLite search, and DOCX/Markdown export.",
		},
		{
			ID:          "magi",
			Title:       "The Gift of the Magi",
			Author:      "O. Henry (1905)",
			Category:    "Short Story / Moral Fable",
			Badge:       "Full Unabridged · Short Classic",
			Stats:       "3 Movements · ~2.1k words",
			Description: "O. Henry's luminous Christmas Eve tale of Della and Jim—two cash-strapped newlyweds who each secretly sacrifice their single greatest treasure for the other.",
			Highlights:  "Compact 3-part short-story showcase, classic situational irony, OCEAN profiles, NYC sub-locations, and Christmas Eve pork chops & coffee in Food & Drink.",
		},
		{
			ID:          "monkeyspaw",
			Title:       "The Monkey’s Paw",
			Author:      "W. W. Jacobs (1902)",
			Category:    "Gothic Horror / Faustian Bargain",
			Badge:       "Full Unabridged · 3 Parts",
			Stats:       "3 Parts · ~3.9k words",
			Description: "The chilling classic of a mummified talisman granting three wishes—and the devastating price of meddling with fate at isolated Laburnam Villa.",
			Highlights:  "Masterclass in the Faustian Bargain archetype and escalating dread, complete OCEAN sheets, UK Ofcom phone & sub-locations, and fireside Food & Drink.",
		},
	}
}

// Install installs the requested sample project by ID into the user's projects directory and opens it.
func Install(ctx context.Context, mgr *service.Manager, id string) (*model.ProjectMeta, error) {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "bartleby":
		return InstallBartlebySample(ctx, mgr)
	case "kalila":
		return installKalilaSample(ctx, mgr)
	case "esther":
		return installEstherSample(ctx, mgr)
	case "dracula":
		return installDraculaSample(ctx, mgr)
	case "carmilla":
		return installCarmillaSample(ctx, mgr)
	case "macbeth":
		return installMacbethSample(ctx, mgr)
	case "matthew":
		return installMatthewSample(ctx, mgr)
	case "aeneid":
		return installAeneidSample(ctx, mgr)
	case "magi":
		return installMagiSample(ctx, mgr)
	case "monkeyspaw":
		return installMonkeysPawSample(ctx, mgr)
	default:
		return nil, fmt.Errorf("unknown sample project %q", id)
	}
}

func loadGzippedChapters(filename string) ([]rawSampleChapter, error) {
	gzBytes, err := sampleDataFS.ReadFile("data/" + filename)
	if err != nil {
		return nil, fmt.Errorf("read embedded sample %s: %w", filename, err)
	}
	gr, err := gzip.NewReader(bytes.NewReader(gzBytes))
	if err != nil {
		return nil, err
	}
	defer gr.Close()
	raw, err := io.ReadAll(gr)
	if err != nil {
		return nil, err
	}
	var chapters []rawSampleChapter
	if err := json.Unmarshal(raw, &chapters); err != nil {
		return nil, err
	}
	return chapters, nil
}

type sampleLocMeta struct {
	Address, PostalCode, Phone, Coordinates, What3Words, Purpose, SettingType string
}

type sampleSubLoc struct {
	ParentIdx   int
	Name        string
	Purpose     string
	SettingType string
	Desc        string
}

type sampleBlueprint struct {
	ProjectTitle string
	Author       string
	Language     string
	Dictionary   []string
	Premise      string
	Fabula       string
	Setting      string
	Strands      []struct {
		Name, Desc string
		Keywords   []string
	}
	Locations []struct {
		Name, Nation, State, City, Desc string
		Keywords                        []string
	}
	LocationMeta map[int]sampleLocMeta
	SubLocations []sampleSubLoc
	Foods        []sampleFoodSpec
	MainChars    []mainCharSheet
	SecChars     []struct {
		Name, Desc string
		Keywords   []string
	}
	DefaultPOV     string
	DefaultPOVChar int // index into MainChars, -1 for none
	BaseDate       time.Time
	DateStepDays   int
}

func installFromBlueprint(ctx context.Context, mgr *service.Manager, bp sampleBlueprint, chapters []rawSampleChapter) (*model.ProjectMeta, error) {
	lang := bp.Language
	if lang == "" {
		lang = "en-us"
	}
	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, bp.ProjectTitle, bp.Author, lang)
	if err != nil {
		return nil, err
	}

	for _, w := range bp.Dictionary {
		_ = projSvc.AddProjectDictionaryWord(ctx, w)
	}

	archSvc := service.NewArchitectureService(mgr)
	_, _ = archSvc.Save(ctx, "premise", bp.Premise, model.StatusDone)
	_, _ = archSvc.Save(ctx, "fabula", bp.Fabula, model.StatusDone)
	_, _ = archSvc.Save(ctx, "setting", bp.Setting, model.StatusDone)

	strandSvc := service.NewStrandService(mgr)
	strandIDs := make([]int64, len(bp.Strands))
	for i, s := range bp.Strands {
		st, err := strandSvc.Create(ctx, s.Name)
		if err == nil {
			_, _ = strandSvc.Update(ctx, st.ID, st.Name, s.Desc, model.StatusDone)
			strandIDs[i] = st.ID
		}
	}

	locSvc := service.NewLocationService(mgr)
	locIDs := make([]int64, len(bp.Locations))
	for i, l := range bp.Locations {
		metaLoc := bp.LocationMeta[i]
		loc, err := locSvc.CreateWithParent(ctx, nil, l.Name, l.Nation, l.State, l.City, metaLoc.Purpose, metaLoc.SettingType)
		if err == nil {
			_, _ = locSvc.UpdateDetails(ctx, loc.ID, service.LocationUpdateInput{
				Location:        loc.Location,
				Nation:          loc.Nation,
				State:           loc.State,
				City:            loc.City,
				Address:         metaLoc.Address,
				PostalCode:      metaLoc.PostalCode,
				Phone:           metaLoc.Phone,
				Coordinates:     metaLoc.Coordinates,
				What3Words:      metaLoc.What3Words,
				BuildingPurpose: metaLoc.Purpose,
				SettingType:     metaLoc.SettingType,
				HTML:            l.Desc,
				Status:          model.StatusDone,
			})
			locIDs[i] = loc.ID
		}
	}
	for _, sl := range bp.SubLocations {
		if sl.ParentIdx >= 0 && sl.ParentIdx < len(locIDs) && locIDs[sl.ParentIdx] > 0 {
			pid := locIDs[sl.ParentIdx]
			if child, err := locSvc.CreateWithParent(ctx, &pid, sl.Name, "", "", "", sl.Purpose, sl.SettingType); err == nil {
				_, _ = locSvc.UpdateDetails(ctx, child.ID, service.LocationUpdateInput{
					ParentID:        &pid,
					Location:        child.Location,
					Nation:          child.Nation,
					State:           child.State,
					City:            child.City,
					BuildingPurpose: sl.Purpose,
					SettingType:     sl.SettingType,
					HTML:            sl.Desc,
					Status:          model.StatusDone,
				})
			}
		}
	}
	if len(bp.Foods) > 0 {
		populateSampleFoods(ctx, mgr, bp.Foods)
	}

	charSvc := service.NewCharacterService(mgr)
	mainIDs := make([]int64, len(bp.MainChars))
	for i, mc := range bp.MainChars {
		c, err := populateMainCharacter(ctx, charSvc, mc)
		if err == nil {
			mainIDs[i] = c.ID
		}
	}

	secIDs := make([]int64, len(bp.SecChars))
	for i, sc := range bp.SecChars {
		c, err := charSvc.CreateSecondary(ctx, sc.Name)
		if err == nil {
			_, _ = charSvc.UpdateSecondary(ctx, c.ID, c.Name, sc.Desc, model.StatusDone)
			secIDs[i] = c.ID
		}
	}

	chSvc := service.NewChapterService(mgr)
	sceneSvc := service.NewSceneService(mgr)

	sceneIndex := 0
	for _, rch := range chapters {
		ch, err := chSvc.Create(ctx, rch.Title)
		if err != nil {
			return nil, err
		}
		_, _ = chSvc.SaveReason(ctx, ch.ID, fmt.Sprintf("<p>Narrative progression, thematic development, and character arcs for <b>%s</b>.</p>", rch.Title), model.StatusDone)

		for _, rsc := range rch.Scenes {
			sc, err := sceneSvc.Create(ctx, ch.ID, rsc.Title)
			if err != nil {
				return nil, err
			}
			if _, err := sceneSvc.SaveActiveContent(ctx, sc.ID, rsc.HTML, model.StatusDone); err != nil {
				return nil, err
			}

			lowerText := strings.ToLower(rsc.Title + " " + rsc.HTML)
			var refs []model.CharacterRef
			for i, mc := range bp.MainChars {
				if mainIDs[i] > 0 && containsAny(lowerText, mc.Keywords) {
					refs = append(refs, model.CharacterRef{Kind: "main", ID: mainIDs[i]})
				}
			}
			for i, scSpec := range bp.SecChars {
				if secIDs[i] > 0 && containsAny(lowerText, scSpec.Keywords) {
					refs = append(refs, model.CharacterRef{Kind: "secondary", ID: secIDs[i]})
				}
			}

			var matchedStrands []int64
			for i, st := range bp.Strands {
				if strandIDs[i] > 0 && containsAny(lowerText, st.Keywords) {
					matchedStrands = append(matchedStrands, strandIDs[i])
				}
			}
			if len(matchedStrands) == 0 && len(strandIDs) > 0 && strandIDs[0] > 0 {
				matchedStrands = append(matchedStrands, strandIDs[0])
			}

			var matchedLoc *int64
			for i, l := range bp.Locations {
				if locIDs[i] > 0 && containsAny(lowerText, l.Keywords) {
					id := locIDs[i]
					matchedLoc = &id
					break
				}
			}
			if matchedLoc == nil && len(locIDs) > 0 && locIDs[0] > 0 {
				id := locIDs[0]
				matchedLoc = &id
			}

			tags := service.SceneTagsInput{
				LocationID:    matchedLoc,
				POVType:       bp.DefaultPOV,
				CharacterRefs: refs,
				StrandIDs:     matchedStrands,
			}
			if bp.DefaultPOVChar >= 0 && bp.DefaultPOVChar < len(mainIDs) && mainIDs[bp.DefaultPOVChar] > 0 && model.POVRequiresCharacter(bp.DefaultPOV) {
				pid := mainIDs[bp.DefaultPOVChar]
				tags.POVCharacterKind = "main"
				tags.POVCharacterID = &pid
			}
			if !bp.BaseDate.IsZero() {
				step := bp.DateStepDays
				if step <= 0 {
					step = 1
				}
				dt := bp.BaseDate.AddDate(0, 0, sceneIndex*step)
				tags.TimeGregorian = true
				tags.SceneTime = dt.Format("2006-01-02T10:00")
			}
			_, _ = sceneSvc.UpdateActiveTags(ctx, sc.ID, tags)
			sceneIndex++
		}
	}

	return meta, nil
}

func containsAny(haystack string, keywords []string) bool {
	for _, kw := range keywords {
		if kw != "" && strings.Contains(haystack, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

func installCarmillaSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	chapters, err := loadGzippedChapters("carmilla.json.gz")
	if err != nil {
		return nil, err
	}
	bp := sampleBlueprint{
		ProjectTitle: "Carmilla (Sample)",
		Author:       "Joseph Sheridan Le Fanu",
		Dictionary:   []string{"Carmilla", "Mircalla", "Karnstein", "Styria", "Spielsdorf", "Hesselius", "schloss", "Vordenburg"},
		Premise:      `<p>In an isolated Styrian castle, a lonely young woman named <b>Laura</b> welcomes a captivating, nocturnal stranger—<b>Carmilla</b>—only to uncover an ancient Karnstein family curse as a mysterious wasting illness creeps across the countryside.</p>`,
		Fabula:       `<p>Framed as a case paper of Dr. Martin Hesselius, Laura recounts her childhood nightmare, the sudden carriage accident that brings Carmilla into her father's schloss, Carmilla's uncanny resemblance to the 1698 portrait of Countess Mircalla Karnstein, Laura's escalating nocturnal visions, and General Spielsdorf's revelation culminating in the ruined chapel of Karnstein.</p>`,
		Setting:      `<p><b>Styria, Austria, 19th century.</b> A picturesque, forest-ringed feudal schloss seven miles from the nearest inhabited village, nearby peasant hamlets, and the overgrown medieval ruins of Karnstein.</p>`,
		Strands: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"The Nocturnal Intruder & Dreams", "<p>Laura's recurring visions of the dark cat-like creature, the piercing sting at her breast, and Carmilla's strange daytime lethargy.</p>", []string{"dream", "night", "cat", "sleep", "blood", "throat", "shadow"}},
			{"The Secret of Countess Mircalla", "<p>Clues linking Carmilla to the anagrammatic 1698 portrait of Mircalla, Countess Karnstein.</p>", []string{"portrait", "mircalla", "karnstein", "millarca", "anagram", "tomb", "chapel"}},
			{"Friendship, Isolation & Dread", "<p>The intense, unsettling intimacy between Laura and her mysterious guest inside the lonely schloss.</p>", []string{"carmilla", "father", "friend", "love", "lonely", "schloss"}},
		},
		Locations: []struct {
			Name, Nation, State, City, Desc string
			Keywords                        []string
		}{
			{"The Schloss in Styria", "Austria", "Styria", "Schloss", "<p>Laura's solitary family castle surrounded by ancient oaks, drawbridge, and forest roads.</p>", []string{"schloss", "castle", "room", "window", "drawbridge"}},
			{"Ruins & Chapel of Karnstein", "Austria", "Styria", "Karnstein", "<p>The deserted, ivy-choked medieval village and ruined chapel hiding the hidden tomb of Countess Mircalla.</p>", []string{"karnstein", "ruin", "chapel", "tomb", "grave"}},
			{"Graz", "Austria", "Styria", "Graz", "<p>The regional capital where Baron Vordenburg resides and keeps his ancestral manuscripts.</p>", []string{"gratz", "graz", "vordenburg", "city"}},
		},
		LocationMeta: map[int]sampleLocMeta{
			0: {Coordinates: "47.0707, 15.4395", Purpose: "Feudal Forest Castle", SettingType: "both"},
			1: {Purpose: "Abandoned Gothic Chapel & Ruins", SettingType: "both"},
			2: {Coordinates: "47.0707, 15.4395", Purpose: "Regional Capital City", SettingType: "both"},
		},
		SubLocations: []sampleSubLoc{
			{ParentIdx: 0, Name: "Laura’s Bedchamber", Purpose: "Private Bedroom", SettingType: "interior", Desc: "<p>High-windowed castle bedroom where Laura suffers the recurring dream of the dark cat-like intruder and the needle-sharp sting.</p>"},
			{ParentIdx: 1, Name: "Marble Tomb of Countess Mircalla", Purpose: "Hidden Crypt Vault", SettingType: "interior", Desc: "<p>Overgrown stone monument inside the ruined chapel hiding Countess Mircalla Karnstein’s blood-filled coffin.</p>"},
		},
		Foods: []sampleFoodSpec{
			{
				Name:              "Carmilla’s Afternoon Chocolate",
				Category:          "Drink & Beverage",
				Origin:            "Austrian Aristocratic Households (19th Century)",
				SensoryNotes:      "Rich, bitter-sweet steaming hot drinking chocolate served in fine porcelain after noon",
				StorySignificance: "Carmilla never joins the family for breakfast or hearty meals—taking only a single cup of chocolate each afternoon, an early uncanny clue to her true nature.",
				HTML:              "<p>Le Fanu uses Carmilla’s delicate refusal of ordinary food to create quiet Gothic unease long before the vampire revelation.</p>",
			},
		},
		MainChars: []mainCharSheet{
			{
				Name: "Laura",
				PersonalQA: map[int]string{
					0: "<p>Laura.</p>", 1: "<p>Withheld (her English father's surname is never stated; her mother descended from the Styrian Karnsteins).</p>",
					2: "<p>None; fondly called 'my dear child' by her father.</p>", 3: "<p>Female.</p>",
					4: "<p>Nineteen during the central events (recounting a childhood vision from age six).</p>",
					5: "<p>Styria, Austrian Empire.</p>", 6: "<p>A secluded feudal schloss deep in the Styrian forest.</p>",
					7: "<p>Privately educated by resident French and Swiss governesses; fluent in English, French, and German.</p>",
					8: "<p>Young gentlewoman and heiress managing life at her father's estate.</p>",
					9: "<p>Wealthy enough to maintain a romantic castle and servants in Styria, though modest by London standards.</p>",
					10: "<p>A picturesque antique schloss with timbered drawbridge, gothic turrets, and wooded grounds.</p>",
					11: "<p>Her father owns the estate.</p>",
					12: "<p>Healthy and spirited until Carmilla's arrival drains her into pale, languid exhaustion.</p>",
				},
				Physionomy: "<p>Youthful, delicate, and fair-complexioned; grows visibly paler and hollowed beneath the eyes as the nocturnal attacks progress, marked by a faint blue puncture spot just below her throat.</p>",
				Behaviors:  "<p>Speaks with earnest candour and vivid sensory recall. Enjoys twilight walks on the schloss grounds, reading poetry, and drawing, yet becomes dreamy and reluctant to alarm her father even as dread mounts.</p>",
				Sociology:  "<p>Deeply devoted to her widowed father and affectionate with Madame Perrodon and Mademoiselle De Lafontaine. Craves a companion her own age—making her intensely vulnerable to Carmilla's ardent intimacy.</p>",
				Psychology: "<p>Imaginative, affectionate, observant, and deeply lonely in her forest seclusion. Torn between fascination and involuntary recoil whenever Carmilla's tenderness turns feverish.</p>",
				Ideas:      "<p>Devout Protestant raised in a rational household; loves music, hymns, and woodland scenery, and longs for travel and society beyond her quiet valley.</p>",
				LifeBefore: "<p>Raised by her retired English father in a remote Styrian castle after her mother's early death, forever marked by a terrifying childhood nightmare at age six of a beautiful lady who comforted and then pierced her breast.</p>",
				Conflict:   "<p>Torn between magnetic fascination and growing terror toward her enigmatic guest as her own vitality drains away night after night.</p>",
				Evolution:  "<p>Moves from sheltered innocence to hard-won survival, travelling in Italy afterward yet forever haunted by the imagined sound of Carmilla's light footstep at the drawing-room door.</p>",
				Ocean:      &model.OceanProfile{Openness: 76, Conscientiousness: 64, Extraversion: 42, Agreeableness: 84, Neuroticism: 66, AgreeablenessNote: "Trusting and starved for friendship in forest isolation."},
				Keywords:   []string{"laura", "i ", "my father", "dream"},
			},
			{
				Name: "Carmilla (Mircalla, Countess Karnstein)",
				PersonalQA: map[int]string{
					0: "<p>Carmilla (anagram of her true name, Mircalla, and earlier alias Millarca).</p>",
					1: "<p>Countess Karnstein.</p>", 2: "<p>Millarca (used at General Spielsdorf's home).</p>",
					3: "<p>Female.</p>", 4: "<p>Appears eternally around nineteen; actually over 150 years old (portrait dated 1698).</p>",
					5: "<p>Karnstein, Styria.</p>", 6: "<p>Officially a wandering noble guest; secretly rests in a blood-filled marble tomb beneath Karnstein's ruined chapel.</p>",
					7: "<p>Aristocratic education of the 17th-century Central European nobility.</p>",
					8: "<p>Immortal aristocratic revenant / vampire.</p>", 9: "<p>Commands ancestral jewels, an ornate coach, and loyal nocturnal attendants.</p>",
					10: "<p>Guest chambers in aristocratic castles by night; an overgrown ruined chapel vault by day.</p>",
					11: "<p>Ancestral domain now lies in ruins.</p>",
					12: "<p>Supernaturally youthful and strong despite feigned daytime languor; sustained strictly by living blood.</p>",
				},
				Physionomy: "<p>Slender, wonderfully graceful, and hauntingly beautiful: rich dark-brown wavy hair falling past her shoulders, large dark lustrous eyes, small refined features, and strikingly sharp needle-like teeth glimpsed in moments of passion.</p>",
				Behaviors:  "<p>Sleeps late past noon behind locked doors, takes only chocolate, walks with slow languid grace, and speaks in low, musical, fiercely possessive whispers. Recoils violently from funeral hymns and religious symbols.</p>",
				Sociology:  "<p>Refuses to answer any question about her family, lineage, or travels. Forms intense, exclusive attachments to young noblewomen descended from or connected to her own region, isolating them from protectors.</p>",
				Psychology: "<p>Languid, fiercely passionate, secretive, capricious, and predatory—capable of sudden icy fury when challenged, yet genuinely obsessive in her longing for Laura's complete surrender.</p>",
				Ideas:      "<p>Despises Christian liturgy and conventional morality; speaks of death and love as an ecstatic union in which the beloved must 'die into' her life.</p>",
				LifeBefore: "<p>Born Countess Mircalla Karnstein in late 17th-century Styria; mourned by a Moravian nobleman who hid her tomb from vampire hunters, enabling her centuries-long return under anagrammatic identities.</p>",
				Conflict:   "<p>Driven by predatory obsession while bound by strict supernatural laws—compelled to use anagrams of her true name, sleep in her grave, and hide her past from suspicion.</p>",
				Evolution:  "<p>Shifts from languid, tender guest to cornered revenant unmasked by General Spielsdorf and Baron Vordenburg in the ruined chapel of Karnstein.</p>",
				Ocean:      &model.OceanProfile{Openness: 68, Conscientiousness: 52, Extraversion: 48, Agreeableness: 16, Neuroticism: 74, AgreeablenessNote: "Intensely possessive and predatory behind aristocratic charm."},
				Keywords:   []string{"carmilla", "mircalla", "millarca"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Laura's Father", "<p>Kind-hearted retired Austrian-service Englishman and widower; fiercely protective yet initially rationalist and skeptical of supernatural explanations until General Spielsdorf's testimony.</p>", []string{"father", "papa"}},
			{"General Spielsdorf", "<p>Grief-stricken retired imperial officer and family friend whose beloved ward Bertha Rheinfeldt fell victim to 'Millarca'; leads the expedition to Karnstein.</p>", []string{"general", "spielsdorf", "bertha"}},
			{"Madame Perrodon & Mademoiselle De Lafontaine", "<p>Laura's affectionate French and Swiss governesses at the schloss, who first notice Carmilla's strange locked-room absences and Laura's failing health.</p>", []string{"perrodon", "lafontaine", "madame"}},
			{"Baron Vordenburg", "<p>Scholarly descendant of the Moravian nobleman who loved Mircalla and concealed her grave; supplies the decisive historical key to locating her tomb.</p>", []string{"vordenburg", "baron"}},
		},
		DefaultPOV:     "1stOnMajor",
		DefaultPOVChar: 0,
		BaseDate:       time.Date(1871, 8, 1, 0, 0, 0, 0, time.UTC),
		DateStepDays:   2,
	}
	return installFromBlueprint(ctx, mgr, bp, chapters)
}

func installMacbethSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	chapters, err := loadGzippedChapters("macbeth.json.gz")
	if err != nil {
		return nil, err
	}
	bp := sampleBlueprint{
		ProjectTitle: "Macbeth (Sample)",
		Author:       "William Shakespeare",
		Dictionary:   []string{"Macbeth", "Banquo", "Macduff", "Dunsinane", "Birnam", "Forres", "Inverness", "Glamis", "Cawdor", "Fleance", "Hecate", "hurlyburly"},
		Premise:      `<p>Spurred by three witches' prophecy and his wife's ruthless resolve, Scottish general <b>Macbeth</b> murders King Duncan to seize the throne—unleashing a spiral of paranoia, tyranny, and civil war.</p>`,
		Fabula:       `<p><b>Act I:</b> Victory in battle, the Witches' prophecy, and Lady Macbeth's plot at Inverness. <b>Act II:</b> Duncan's murder and Macbeth's coronation. <b>Act III:</b> Banquo's assassination and the ghost at the banquet. <b>Act IV:</b> The equivocating apparitions and the slaughter of Macduff's family. <b>Act V:</b> Lady Macbeth's sleepwalking, Birnam Wood marching on Dunsinane, and Macduff's vengeance.</p>`,
		Setting:      `<p><b>11th-century Scotland</b> (and brief scenes in England): windswept heaths, torchlit stone castles at Inverness and Forres, Fife, and the besieged fortress of Dunsinane.</p>`,
		Strands: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Prophecy & Equivocation", "<p>The Weird Sisters' riddles and apparitions that lure Macbeth into fatal overconfidence.</p>", []string{"witch", "weird", "prophecy", "birnam", "apparition", "cauldron", "hecate"}},
			{"Vaulting Ambition & Tyranny", "<p>The bloody ascent from loyal Thane of Glamis to paranoid tyrant of Scotland.</p>", []string{"king", "crown", "throne", "duncan", "banquo", "murder", "tyrant"}},
			{"Guilt, Blood & Madness", "<p>Daggers of the mind, sleeplessness, Banquo's ghost, and Lady Macbeth's unwashed hands.</p>", []string{"blood", "sleep", "ghost", "dagger", "spot", "hand", "guilt"}},
		},
		Locations: []struct {
			Name, Nation, State, City, Desc string
			Keywords                        []string
		}{
			{"Inverness Castle", "Scotland", "Highlands", "Inverness", "<p>Macbeth's castle where King Duncan is welcomed and murdered in his sleep.</p>", []string{"inverness", "court within the castle", "macbeth's castle"}},
			{"Blasted Heath & Cavern", "Scotland", "Moray", "Forres", "<p>Thunder-struck moorland and dark cavern where the Weird Sisters summon prophecies.</p>", []string{"heath", "open place", "cavern"}},
			{"Royal Palace at Forres", "Scotland", "Moray", "Forres", "<p>Seat of the Scottish crown and site of the haunted royal banquet.</p>", []string{"forres", "palace", "banquet"}},
			{"Dunsinane Castle & Birnam Wood", "Scotland", "Perthshire", "Dunsinane", "<p>Macbeth's final stronghold as Malcolm's army advances behind boughs cut from Birnam Wood.</p>", []string{"dunsinane", "birnam", "country near"}},
			{"England (King Edward's Court)", "England", "", "London", "<p>Sanctuary where Malcolm tests Macduff's loyalty and raises an army.</p>", []string{"england"}},
		},
		LocationMeta: map[int]sampleLocMeta{
			0: {Coordinates: "57.4762, -4.2255", Purpose: "Fortified Highland Castle", SettingType: "both"},
			1: {Coordinates: "57.6095, -3.6122", Purpose: "Stormy Moorland & Cavern", SettingType: "exterior"},
			2: {Coordinates: "57.6095, -3.6122", Purpose: "Royal Scottish Palace", SettingType: "interior"},
			3: {Coordinates: "56.4694, -3.2797", Purpose: "Hilltop Fortress & Forest", SettingType: "both"},
			4: {Coordinates: "51.5007, -0.1246", Purpose: "Royal English Court", SettingType: "interior"},
		},
		SubLocations: []sampleSubLoc{
			{ParentIdx: 0, Name: "King Duncan’s Guest Chamber", Purpose: "Royal Bedchamber", SettingType: "interior", Desc: "<p>Upper stone chamber where King Duncan sleeps peacefully after praising Inverness’s sweet air—and where Macbeth commits regicide.</p>"},
			{ParentIdx: 2, Name: "The Great Banquet Hall at Forres", Purpose: "State Dining Hall", SettingType: "interior", Desc: "<p>Torchlit feast hall where Banquo’s blood-matted ghost takes Macbeth’s royal stool before the terrified Scottish thanes.</p>"},
		},
		Foods: []sampleFoodSpec{
			{
				Name:              "The Haunted Royal Banquet at Forres",
				Category:          "Feast & Banquet",
				Origin:            "11th-Century Scottish Royal Court",
				SensoryNotes:      "Spiced ale, roasted venison, trencher bread, and clinking goblets silenced by Macbeth’s terror",
				StorySignificance: "Hospitality and shared food symbolise lawful kingship—Macbeth’s inability to sit peacefully at his own feast exposes his guilt to the entire nobility.",
				HTML:              "<p><i>“May good digestion wait on appetite, and health on both!”</i> — Macbeth’s ironic toast moments before Banquo’s ghost shatters the banquet.</p>",
			},
			{
				Name:              "The Witches’ Cauldron Brew",
				Category:          "Holiday & Ritual Food",
				Origin:            "Scottish Heath & Dark Cavern",
				SensoryNotes:      "Bubbling, acrid smoke and grotesque magical ingredients — a twisted anti-feast",
				StorySignificance: "Acts as a dark inversion of a nourishing meal: feeding Macbeth’s hubris with equivocating prophecies.",
				HTML:              "<p><i>“Double, double toil and trouble; Fire burn and cauldron bubble.”</i></p>",
			},
		},
		MainChars: []mainCharSheet{
			{
				Name: "Macbeth",
				PersonalQA: map[int]string{
					0: "<p>Macbeth.</p>", 1: "<p>Son of Sinel (Scottish noble house of Glamis).</p>",
					2: "<p>'Bellona's bridegroom' (by admiring soldiers); later 'the tyrant' and 'hell-hound'.</p>",
					3: "<p>Male.</p>", 4: "<p>Prime middle age (late 30s to early 40s), seasoned commander.</p>",
					5: "<p>Scotland.</p>", 6: "<p>Inverness Castle, then the Royal Palace at Forres, and finally Dunsinane Castle.</p>",
					7: "<p>Noble martial training in warfare, court etiquette, and statecraft.</p>",
					8: "<p>Thane of Glamis, Thane of Cawdor, General of Scotland, and usurping King of Scotland.</p>",
					9: "<p>Great aristocratic wealth and royal revenues.</p>",
					10: "<p>Fortified medieval Scottish stone castles.</p>", 11: "<p>Holds estates by feudal grant and later seizes the crown.</p>",
					12: "<p>Physically formidable warrior, progressively ravaged by insomnia, hallucinations, and dread.</p>",
				},
				Physionomy: "<p>Commanding, battle-hardened soldier with a scarred warrior's frame; as king, grows gaunt, hollow-eyed from sleeplessness, and tense with perpetual vigilance.</p>",
				Behaviors:  "<p>Speaks in dense, startlingly poetic imagery—even in terror. Starts violently at shadows, addresses invisible daggers and ghosts at state feasts, and shifts from courtly deference to barking tyrannical commands.</p>",
				Sociology:  "<p>Starts deeply bonded to Lady Macbeth ('my dearest partner of greatness') and respected by Banquo and Duncan; steadily isolates himself through murder until only paid spies and terrified servants remain.</p>",
				Psychology: "<p>Fiercely imaginative, courageous in war, yet tormented by visions and desperate for absolute certainty. His conscience is acutely alive—which makes his plunge into blood all the more harrowing.</p>",
				Ideas:      "<p>Haunted by moral law and the afterlife ('we'd jump the life to come'), yet seduced by fatalistic prophecy until he concludes life is 'a tale told by an idiot, signifying nothing'.</p>",
				LifeBefore: "<p>Celebrated Scottish general and Thane of Glamis, praised by King Duncan for supreme valor against Norwegian invaders and the rebel Macdonwald.</p>",
				Conflict:   "<p>Torn between moral horror at regicide and intoxicating ambition fanned by prophecy and his wife's challenge to his manhood.</p>",
				Evolution:  "<p>Hardens from hesitant conspirator into a blood-soaked, numb, nihilistic tyrant who fights with cornered animal courage when Birnam Wood moves to Dunsinane.</p>",
				Ocean:      &model.OceanProfile{Openness: 74, Conscientiousness: 58, Extraversion: 62, Agreeableness: 18, Neuroticism: 92, NeuroticismNote: "Haunted by vivid hallucinations, insomnia, and escalating paranoia."},
				Keywords:   []string{"macbeth"},
			},
			{
				Name: "Lady Macbeth",
				PersonalQA: map[int]string{
					0: "<p>Lady Macbeth (historically Gruoch; unnamed in the play).</p>", 1: "<p>Macbeth (by marriage).</p>",
					2: "<p>'My dearest partner of greatness'; later condemned by Malcolm as Macbeth's 'fiend-like queen'.</p>",
					3: "<p>Female.</p>", 4: "<p>30s.</p>", 5: "<p>Scotland.</p>",
					6: "<p>Inverness Castle, then Forres and Dunsinane.</p>",
					7: "<p>High noble upbringing; razor-sharp rhetorical command.</p>",
					8: "<p>Chatelaine of Inverness and later Queen of Scotland.</p>",
					9: "<p>Noble and royal wealth.</p>", 10: "<p>Stone castles of Inverness, Forres, and Dunsinane.</p>",
					11: "<p>Co-holder of Macbeth's estates and crown.</p>",
					12: "<p>Initially steely and composed; breaks down into chronic somnambulism, mental collapse, and apparent suicide.</p>",
				},
				Physionomy: "<p>Regal, poised, and intense in Act I; by Act V, pale, candle-lit, hollow-cheeked, with eyes open yet 'their sense is shut' as she wanders the dark corridors.</p>",
				Behaviors:  "<p>Masterful hostess who masks murderous intent behind radiant hospitality. In private, challenges Macbeth with sharp, rhythmic rhetoric; in madness, obsessively scrubs imaginary blood from her hands while whispering fragments of the murders.</p>",
				Sociology:  "<p>Initially Macbeth's closest confidante and strategist; once crowned, Macbeth shuts her out of his new murder plots (Banquo, Lady Macduff), leaving her tragically alone.</p>",
				Psychology: "<p>Sharp, decisive, persuasive in crisis—invokes dark spirits to 'unsex' herself and suppress remorse, proving that her humanity was never truly absent, only dangerously repressed.</p>",
				Ideas:      "<p>Initially pragmatic and sceptical of superstition ('a little water clears us of this deed'), before guilt shatters her illusion that the past can be undone.</p>",
				LifeBefore: "<p>Macbeth's devoted, fiercely ambitious partner at Inverness Castle; hints at having once nursed a child who died young.</p>",
				Conflict:   "<p>Forces herself to suppress compassion to steel her husband, only for repressed guilt and marital estrangement to fracture her sanity.</p>",
				Evolution:  "<p>Transforms from iron-willed architect of Duncan's murder into a shattered sleepwalker crying 'Out, damned spot!' and dying unseen behind Dunsinane's walls.</p>",
				Ocean:      &model.OceanProfile{Openness: 60, Conscientiousness: 84, Extraversion: 70, Agreeableness: 14, Neuroticism: 86, NeuroticismNote: "Represses guilt under iron will until somnambulism breaks her mind."},
				Keywords:   []string{"lady macbeth"},
			},
			{
				Name: "Banquo",
				PersonalQA: map[int]string{
					0: "<p>Banquo.</p>", 1: "<p>Thane of Lochaber (noble Scottish house).</p>",
					2: "<p>Father to a line of kings (by prophecy).</p>", 3: "<p>Male.</p>",
					4: "<p>Late 30s to 40s.</p>", 5: "<p>Scotland.</p>", 6: "<p>Scottish estates and royal court at Forres.</p>",
					7: "<p>Noble military and court education.</p>", 8: "<p>Scottish General and royal councillor.</p>",
					9: "<p>Wealthy Scottish thane.</p>", 10: "<p>Feudal Scottish stronghold.</p>", 11: "<p>Owns ancestral estates.</p>",
					12: "<p>Vigorous, battle-tested warrior until ambushed by Macbeth's hired murderers.</p>",
				},
				Physionomy: "<p>Stalwart, dignified soldier; returns at the royal banquet as a silent, blood-matted apparition with 'twenty trenched gashes on his head'.</p>",
				Behaviors:  "<p>Measured, watchful, and courteous; prays for protection from 'cursed thoughts' in sleep and rides faithfully with his young son Fleance.</p>",
				Sociology:  "<p>Macbeth's loyal comrade-in-arms turned wary foil; devoted father to Fleance whose final cry ('Fly, good Fleance, fly!') secures his lineage.</p>",
				Psychology: "<p>Wise, cautious, morally grounded, and sceptical of 'the instruments of darkness'—tempted by the prophecy yet refusing to compromise his honour.</p>",
				Ideas:      "<p>Believes integrity and 'bosom franchised and allegiance clear' outweigh any stolen crown.</p>",
				LifeBefore: "<p>Macbeth's noble fellow general, fighting side by side against the Norwegian army and praised equally by King Duncan.</p>",
				Conflict:   "<p>Suspects Macbeth played 'most foully' for the crown while balancing cautious survival with unstained honour.</p>",
				Evolution:  "<p>Murdered by Macbeth's assassins, yet returns as an accusing ghost at the royal feast and as a spectral mirror of eight future kings.</p>",
				Keywords:   []string{"banquo"},
			},
			{
				Name: "Macduff",
				PersonalQA: map[int]string{
					0: "<p>Macduff.</p>", 1: "<p>Thane of Fife.</p>", 2: "<p>'Not of woman born' (delivered by Caesarean section).</p>",
					3: "<p>Male.</p>", 4: "<p>30s.</p>", 5: "<p>Fife, Scotland.</p>",
					6: "<p>Castle of Fife (briefly exiled in England during Macbeth's reign).</p>",
					7: "<p>Noble martial and political upbringing.</p>", 8: "<p>Thane of Fife and liberator of Scotland.</p>",
					9: "<p>Prosperous Scottish nobleman.</p>", 10: "<p>Fife Castle.</p>", 11: "<p>Hereditary Thane of Fife.</p>",
					12: "<p>Strong, resilient swordsman steeled by grief.</p>",
				},
				Physionomy: "<p>Broad-shouldered, resolute Highland nobleman whose face openly shows shock, grief, and righteous anger.</p>",
				Behaviors:  "<p>Direct, uncalculating, and deeply human—refuses hollow court flattery, skips Macbeth's coronation, and pulls his hat over his brows when learning of his family's slaughter.</p>",
				Sociology:  "<p>Devoted husband to Lady Macduff and father to their children; loyal patriot who rallies Prince Malcolm and English allies to save Scotland.</p>",
				Psychology: "<p>Steadfast, candid, and deeply feeling ('I must also feel it as a man'), offering a moral counterweight to Macbeth's hollow notion of manhood.</p>",
				Ideas:      "<p>Places Scotland's justice and lawful kingship above personal comfort, yet learns the agonising cost of leaving loved ones unguarded.</p>",
				LifeBefore: "<p>Loyal Thane of Fife who wakes Inverness Castle the morning after the regicide and discovers King Duncan's murdered body.</p>",
				Conflict:   "<p>Flees to England for Scotland's sake, paying the devastating price of his wife and children's murder by Macbeth's raiders.</p>",
				Evolution:  "<p>Channels devastating grief into focused righteous resolve, slaying Macbeth at Dunsinane and hailing Malcolm as rightful King of Scotland.</p>",
				Keywords:   []string{"macduff"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"King Duncan", "<p>Gracious, trusting King of Scotland whose generosity and gentleness make his midnight murder at Inverness all the more horrific.</p>", []string{"duncan"}},
			{"Malcolm", "<p>Duncan's elder son and rightful heir, who flees to England, shrewdly tests Macduff's integrity, and leads the liberation army camouflaged with Birnam boughs.</p>", []string{"malcolm"}},
			{"The Three Witches", "<p>The Weird Sisters of the heath whose double-edged prophecies and cauldron apparitions catalyze Macbeth's rise and ruin.</p>", []string{"witch", "weird"}},
			{"Lennox & Ross", "<p>Scottish thanes serving as keen eyewitnesses and ironic chorus to the kingdom's descent under Macbeth's tyranny.</p>", []string{"lennox", "ross"}},
		},
		DefaultPOV:     "3rdObjective",
		DefaultPOVChar: -1,
	}
	return installFromBlueprint(ctx, mgr, bp, chapters)
}

func installMatthewSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	chapters, err := loadGzippedChapters("matthew.json.gz")
	if err != nil {
		return nil, err
	}
	bp := sampleBlueprint{
		ProjectTitle: "The Gospel of Matthew — WEB (Sample)",
		Author:       "World English Bible (Public Domain)",
		Dictionary:   []string{"Capernaum", "Pharisees", "Sadducees", "Gethsemane", "Golgotha", "Bethlehem", "Nazareth", "Galilee", "Beatitudes", "Sanhedrin"},
		Premise:      `<p>The complete public-domain <b>World English Bible (WEB)</b> text of the Gospel according to Matthew—tracing the lineage, teachings, parables, miracles, Passion, and Resurrection of Jesus of Nazareth across 28 chapters.</p>`,
		Fabula:       `<p>Structured around five great discourses (including the Sermon on the Mount, Mission Discourse, Parables of the Kingdom, Community Discourse, and Olivet Discourse) framed by the Nativity in Bethlehem, Galilean ministry, triumphal entry into Jerusalem, Crucifixion, and Great Commission.</p>`,
		Setting:      `<p><b>1st-century Judea and Galilee:</b> Bethlehem, Nazareth, the Jordan River, Capernaum and the Sea of Galilee, the hills of Judea, and the Temple courts and environs of Jerusalem.</p>`,
		Strands: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Kingdom of Heaven & Parables", "<p>Teachings, Beatitudes, and parables revealing the nature of the Kingdom of Heaven.</p>", []string{"kingdom", "parable", "blessed", "sower", "mustard", "heaven"}},
			{"Fulfillment of Prophecy", "<p>Connections linking events in Jesus' life to the Hebrew prophets.</p>", []string{"prophet", "fulfilled", "scripture", "written", "david", "messiah"}},
			{"Discipleship & Opposition", "<p>The calling and training of the Twelve alongside mounting conflict with religious and Roman authorities.</p>", []string{"disciples", "pharisees", "sadducees", "pilate", "chief priests", "peter"}},
		},
		Locations: []struct {
			Name, Nation, State, City, Desc string
			Keywords                        []string
		}{
			{"Galilee & Capernaum", "Judea", "Galilee", "Capernaum", "<p>Lakeside hub of Jesus' northern ministry, healings, and parables by the Sea of Galilee.</p>", []string{"galilee", "capernaum", "sea", "boat"}},
			{"Jerusalem & the Temple", "Judea", "", "Jerusalem", "<p>The holy city where the final week, Temple debates, trial, and Crucifixion unfold.</p>", []string{"jerusalem", "temple", "gethsemane", "golgotha", "pilate"}},
			{"Bethlehem & Nazareth", "Judea", "", "Bethlehem", "<p>Birthplace in Judea and childhood home in Galilee.</p>", []string{"bethlehem", "nazareth", "egypt", "herod"}},
			{"Wilderness & Jordan River", "Judea", "", "Jordan", "<p>Site of John's baptism and the forty days of temptation.</p>", []string{"jordan", "wilderness", "bapt"}},
		},
		LocationMeta: map[int]sampleLocMeta{
			0: {Coordinates: "32.8803, 35.5753", Purpose: "Galilean Fishing Town & Lake", SettingType: "both"},
			1: {Coordinates: "31.7781, 35.2354", Purpose: "Holy City & Second Temple", SettingType: "both"},
			2: {Coordinates: "31.7054, 35.2024", Purpose: "Judean Birthplace & Galilean Village", SettingType: "both"},
			3: {Coordinates: "31.8369, 35.5469", Purpose: "Desert River Crossing", SettingType: "exterior"},
		},
		SubLocations: []sampleSubLoc{
			{ParentIdx: 1, Name: "Garden of Gethsemane", Purpose: "Olive Grove on the Mount of Olives", SettingType: "exterior", Desc: "<p>Quiet olive grove outside Jerusalem’s walls where Jesus prays in anguish before his arrest.</p>"},
			{ParentIdx: 1, Name: "The Upper Room (Passover Table)", Purpose: "Private Dining Chamber", SettingType: "interior", Desc: "<p>Room in Jerusalem prepared for the Last Supper with the Twelve.</p>"},
		},
		Foods: []sampleFoodSpec{
			{
				Name:              "Five Barley Loaves & Two Fish",
				Category:          "Feast & Banquet",
				Origin:            "Sea of Galilee, 1st-Century Judea",
				SensoryNotes:      "Warm rustic flatbread and salted Galilean lake fish broken and shared on green grass",
				StorySignificance: "Abundance born from humble generosity—turning a meagre peasant lunch into a meal feeding five thousand.",
				HTML:              "<p>A vivid storytelling anchor linking everyday Galilean fishermen’s food to compassion and miraculous provision (Matthew 14).</p>",
			},
			{
				Name:              "Locusts & Wild Honey",
				Category:          "Ration & Travel Food",
				Origin:            "Judean Wilderness",
				SensoryNotes:      "Sparse, crunchy desert fare sweetened with raw wildflower honey",
				StorySignificance: "Instantly characterizes John the Baptist as an austere wilderness prophet untouched by Herod’s luxury palace.",
				HTML:              "<p>A classic example of defining an entire character’s worldview in four words of food description (Matthew 3:4).</p>",
			},
		},
		MainChars: []mainCharSheet{
			{
				Name: "Jesus of Nazareth",
				PersonalQA: map[int]string{
					0: "<p>Jesus (Yeshua).</p>", 1: "<p>Of Nazareth; son of Joseph, descendant of David and Abraham.</p>",
					2: "<p>Immanuel ('God with us'), the Christ (Messiah), Son of Man, Rabbi.</p>",
					3: "<p>Male.</p>", 4: "<p>Early thirties during his public ministry.</p>",
					5: "<p>Bethlehem of Judea.</p>", 6: "<p>Raised in Nazareth; bases his ministry in Capernaum by the Sea of Galilee, travelling across Galilee and Judea.</p>",
					7: "<p>Deep mastery of the Hebrew Scriptures (Torah, Prophets, and Psalms).</p>",
					8: "<p>Carpenter's son, itinerant teacher, healer, and proclaimed Messiah.</p>",
					9: "<p>Lives simply without personal property ('the Son of Man has nowhere to lay his head').</p>",
					10: "<p>Travels on foot across towns, synagogues, hillsides, and fishing boats.</p>",
					11: "<p>Neither owns nor rents; welcomed into homes of disciples and hosts.</p>",
					12: "<p>Endures forty days of fasting, ceaseless crowds, and the Passion before the Resurrection.</p>",
				},
				Physionomy: "<p>Never described physically in the text, focusing attention wholly on his voice, touch of healing, quiet authority, and luminous transfiguration on the high mountain.</p>",
				Behaviors:  "<p>Teaches crowds from hillsides and boats using vivid everyday parables—sowers, fishermen, vineyards, lost sheep. Withdraws to lonely hills to pray, welcomes children and outcasts, and speaks directly and fearlessly to authorities.</p>",
				Sociology:  "<p>Gathers an unlikely circle of twelve disciples—fishermen, a tax collector, and zealots—while eating with sinners and debating Scribes, Pharisees, and Sadducees.</p>",
				Psychology: "<p>Deeply compassionate toward the weary and marginalized, unflinching against hypocrisy, serene in storm and trial, and steadfast in obedience even in the anguish of Gethsemane.</p>",
				Ideas:      "<p>Proclaims the Kingdom of Heaven: mercy over ritual display, love of neighbour and enemy, fulfilment of the Law and Prophets, and servant leadership.</p>",
				LifeBefore: "<p>Born in Bethlehem of the line of David; carried by Joseph and Mary into Egypt to escape Herod's decree, then raised in Nazareth before baptism in the Jordan.</p>",
				Conflict:   "<p>Proclaims a Kingdom of mercy and justice while confronting entrenched religious hypocrisy, misunderstanding even among his own disciples, and the cross in Jerusalem.</p>",
				Evolution:  "<p>Moves from Galilean teacher and healer through Transfiguration, Passion, and Crucifixion to the risen Lord commissioning his disciples to all nations.</p>",
				Keywords:   []string{"jesus"},
			},
			{
				Name: "Simon Peter",
				PersonalQA: map[int]string{
					0: "<p>Simon.</p>", 1: "<p>Bar-Jonah (son of Jonah).</p>",
					2: "<p>Peter (Petros / Cephas, meaning 'Rock').</p>", 3: "<p>Male.</p>",
					4: "<p>Adult fisherman (late 20s to 30s).</p>", 5: "<p>Galilee (fishing villages along the Sea of Galilee).</p>",
					6: "<p>Capernaum, where Jesus heals his mother-in-law.</p>",
					7: "<p>Practical trade education; unlettered compared to Jerusalem scribes.</p>",
					8: "<p>Commercial fisherman turned chief apostle and spokesman of the Twelve.</p>",
					9: "<p>Modest working-class tradesman sharing nets and boats with Andrew, James, and John.</p>",
					10: "<p>A stone family house in lakeside Capernaum.</p>", 11: "<p>Family household.</p>",
					12: "<p>Hardy, weather-toughened fisherman.</p>",
				},
				Physionomy: "<p>Sturdy, sun-weathered Galilean fisherman accustomed to hauling heavy nets and rowing through sudden lake squalls.</p>",
				Behaviors:  "<p>Impulsive, outspoken, and first to step forward—leaping onto the stormy water, declaring Jesus the Messiah, protesting talk of the cross, and weeping bitterly in the courtyard after his denial.</p>",
				Sociology:  "<p>Brother of Andrew; fishing partner of James and John; married (his mother-in-law lives in Capernaum); natural spokesperson for the Twelve.</p>",
				Psychology: "<p>Passionate, loyal, quick to promise and quick to fear under pressure—learning deep humility through failure and forgiveness.</p>",
				Ideas:      "<p>Initially expects a triumphant earthly Messiah, gradually grasping the harder way of forgiveness ('seventy times seven') and self-sacrifice.</p>",
				LifeBefore: "<p>Galilean fisherman casting nets alongside his brother Andrew by the Sea of Galilee when Jesus calls them to become 'fishers of men'.</p>",
				Conflict:   "<p>Bold in confession ('You are the Christ') yet tested by doubt on the waves and terror in the high priest's courtyard where he denies Jesus three times.</p>",
				Evolution:  "<p>Grows from impulsive fisherman into the humbled, steadfast witness called to gather with the Eleven on the mountain in Galilee.</p>",
				Keywords:   []string{"peter", "simon"},
			},
			{
				Name: "John the Baptist",
				PersonalQA: map[int]string{
					0: "<p>John.</p>", 1: "<p>Son of Zechariah (prophetic ascetic).</p>",
					2: "<p>The Baptist / The Baptizer.</p>", 3: "<p>Male.</p>",
					4: "<p>Early thirties.</p>", 5: "<p>Judea.</p>",
					6: "<p>The wilderness of Judea along the Jordan River; later imprisoned in Herod's fortress.</p>",
					7: "<p>Steeped in prophetic scripture and wilderness asceticism.</p>",
					8: "<p>Prophet and forerunner proclaiming repentance and baptism.</p>",
					9: "<p>Voluntarily poor ascetic.</p>", 10: "<p>Open wilderness camps; later a dungeon cell.</p>",
					11: "<p>Owns nothing.</p>", 12: "<p>Austere and hardy until executed by Herod Antipas.</p>",
				},
				Physionomy: "<p>Lean, sun-burned wilderness prophet dressed in coarse camel's hair cinched with a leather belt.</p>",
				Behaviors:  "<p>Eats locusts and wild honey, baptizes crowds in the Jordan River, and delivers thunderous calls to repentance without flinching before Pharisees or royalty.</p>",
				Sociology:  "<p>Surrounded by devoted disciples and huge crowds from Jerusalem and Judea; openly rebukes Herod Antipas for his unlawful marriage to Herodias.</p>",
				Psychology: "<p>Austere, fearless, humble before Jesus ('I need to be baptized by you'), yet honest enough to send messengers from prison asking for reassurance.</p>",
				Ideas:      "<p>Insists that true repentance must bear concrete fruit of justice and humility, preparing the highway for the coming Kingdom.</p>",
				LifeBefore: "<p>Emerges from the Judean wilderness in the spirit of Elijah to prepare the way of the Lord.</p>",
				Conflict:   "<p>Challenges corrupt religious leaders and King Herod's court, leading to his arrest and eventual martyrdom.</p>",
				Evolution:  "<p>Baptizes Jesus in the Jordan, witnesses the descending Spirit, and bears faithful testimony even from Herod's prison cell.</p>",
				Keywords:   []string{"john"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Mary & Joseph", "<p>Faithful parents of Jesus in the Nativity narrative, guided by angelic dreams through Bethlehem, the flight into Egypt, and the return to Nazareth.</p>", []string{"mary", "joseph"}},
			{"The Twelve Disciples", "<p>The inner circle—including Andrew, James, John, Matthew the tax collector, Thomas, and Judas Iscariot—called to learn, heal, and carry the message to all nations.</p>", []string{"disciples", "twelve", "judas", "thomas", "james"}},
			{"Pontius Pilate", "<p>Roman governor of Judea presiding over the trial of Jesus, symbolically washing his hands as he yields to the crowd's demand.</p>", []string{"pilate"}},
		},
		DefaultPOV:     "3rdOmniscient",
		DefaultPOVChar: -1,
	}
	return installFromBlueprint(ctx, mgr, bp, chapters)
}

func installAeneidSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	chapters, err := loadGzippedChapters("aeneid.json.gz")
	if err != nil {
		return nil, err
	}
	bp := sampleBlueprint{
		ProjectTitle: "The Aeneid — Dryden (Sample)",
		Author:       "Virgil (trans. John Dryden)",
		Dictionary:   []string{"Aeneas", "Anchises", "Ascanius", "Carthage", "Dido", "Turnus", "Latium", "Lavinia", "Pallas", "Evander", "pietas", "Rutulians"},
		Premise:      `<p>Driven from the burning ruins of Troy, Trojan prince <b>Aeneas</b> braves tempests, tragic love in Carthage, and the shadows of the Underworld to found the destiny of Rome in Italy.</p>`,
		Fabula:       `<p><b>Books I–VI (Odyssean Voyages):</b> Storm-tossed arrival at Carthage, Aeneas' flashback of the fall of Troy, his doomed love with Queen Dido, funeral games in Sicily, and descent to the Underworld to see Rome's future. <b>Books VII–XII (Iliadic War):</b> Arrival in Latium, Juno's fury, war against Turnus and the Rutulians, the death of Pallas, and the decisive final duel.</p>`,
		Setting:      `<p><b>The Ancient Mediterranean (Bronze Age myth):</b> Smoldering Troy, the stormy Tyrrhenian Sea, rising Carthage in North Africa, Cumae and the Underworld, and the riverbanks of Latium in Italy.</p>`,
		Strands: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Pietas & the Destiny of Rome", "<p>Aeneas' duty to the gods, his father Anchises, his son Ascanius, and the promised Italian homeland.</p>", []string{"fate", "destiny", "rome", "italy", "latium", "anchors", "gods", "jove"}},
			{"Juno's Wrath & Divine Intervention", "<p>Olympian rivalry between Juno (protecting Carthage and Turnus) and Venus (shielding her son Aeneas).</p>", []string{"juno", "venus", "aeolus", "neptune", "alecto", "olympus"}},
			{"Love, Grief & the Cost of Empire", "<p>Personal losses along the road to empire: Creusa, Anchises, Dido, Nisus and Euryalus, and young Pallas.</p>", []string{"dido", "pallas", "creusa", "anchors", "anchises", "tears", "funeral"}},
		},
		Locations: []struct {
			Name, Nation, State, City, Desc string
			Keywords                        []string
		}{
			{"Carthage", "North Africa", "", "Carthage", "<p>Queen Dido's magnificent rising Phoenician city where the shipwrecked Trojans find refuge.</p>", []string{"carthage", "dido", "tyrian"}},
			{"Troy (Ilium)", "Anatolia", "", "Troy", "<p>The fallen citadel recalled in Book II—the Wooden Horse, Laocoön, and Aeneas carrying his father through the flames.</p>", []string{"troy", "trojan", "priam", "wooden", "ilium"}},
			{"The Underworld (Cumae & Elysium)", "Italy", "Campania", "Cumae", "<p>The Sibyl's cave, the River Styx, Tartarus, and the Elysian Fields where Anchises reveals Rome's future heroes.</p>", []string{"sibyl", "styx", "elys", "underworld", "shades", "tartarus"}},
			{"Latium & the Tiber", "Italy", "Lazio", "Latium", "<p>King Latinus' realm and the battleground of the Trojan-Rutulian war.</p>", []string{"latium", "tiber", "latinus", "turnus", "evander", "laurent"}},
		},
		LocationMeta: map[int]sampleLocMeta{
			0: {Coordinates: "36.8529, 10.3233", Purpose: "Rising Phoenician Capital & Harbour", SettingType: "both"},
			1: {Coordinates: "39.9575, 26.2389", Purpose: "Fallen Bronze-Age Citadel", SettingType: "both"},
			2: {Coordinates: "40.8489, 14.0539", Purpose: "Sibyl’s Cave & Realm of Shades", SettingType: "both"},
			3: {Coordinates: "41.7556, 12.2889", Purpose: "Italian River Valley & Settlement", SettingType: "exterior"},
		},
		SubLocations: []sampleSubLoc{
			{ParentIdx: 0, Name: "Queen Dido’s Marble Banquet Hall", Purpose: "Royal Reception Hall", SettingType: "interior", Desc: "<p>Lantern-lit Phoenician hall where Aeneas recounts the fall of Troy over golden goblets of wine.</p>"},
		},
		Foods: []sampleFoodSpec{
			{
				Name:              "Trojan Flatbread “Tables” (Latium Beach Feast)",
				Category:          "Ration & Travel Food",
				Origin:            "Mouth of the Tiber, Latium (Book VII)",
				SensoryNotes:      "Crisp wheaten trencher-cakes piled with wild forest fruits and roasted game",
				StorySignificance: "Turns a terrifying Harpy curse (“you will eat your own tables from hunger!”) into joyful comic relief when young Ascanius laughs: “Look! We are eating our tables!”—signalling they have reached their promised home.",
				HTML:              "<p>One of antiquity’s cleverest plot reversals built entirely around a simple camp meal (Aeneid Book VII).</p>",
			},
		},
		MainChars: []mainCharSheet{
			{
				Name: "Aeneas",
				PersonalQA: map[int]string{
					0: "<p>Aeneas.</p>", 1: "<p>Royal Trojan line of Dardanus (son of Anchises and the goddess Venus).</p>",
					2: "<p>'Pious Aeneas' (Pius Aeneas), Trojan Chief.</p>", 3: "<p>Male.</p>",
					4: "<p>Mature prime of manhood (mid-30s) following the ten-year Trojan War.</p>",
					5: "<p>Troy (Mount Ida / Ilium).</p>", 6: "<p>Exiled wanderer at sea, briefly guest in Carthage, finally founder in Latium.</p>",
					7: "<p>Princely training in arms, seamanship, sacred rites, and governance.</p>",
					8: "<p>Trojan prince, fleet commander, and destined founder of the Roman lineage.</p>",
					9: "<p>Carries the rescued household gods (Penates) and royal treasures of Troy.</p>",
					10: "<p>Warships, coastal camps, and eventually a fortified settlement on the Tiber.</p>",
					11: "<p>Stateless exile forging a new homeland promised by prophecy.</p>",
					12: "<p>Heroic strength and endurance; wounded by a stray arrow in Book XII and miraculously healed by Venus.</p>",
				},
				Physionomy: "<p>Tall, godlike bearing illuminated by his mother Venus' radiance; broad-shouldered warrior clad in Vulcan's prophetic bronze shield engraved with Rome's future history.</p>",
				Behaviors:  "<p>Hides private anguish behind steady encouragement for his exhausted crew ('put on a cheerful face, though sick at heart'). Performs every sacred sacrifice meticulously and fights with formidable skill.</p>",
				Sociology:  "<p>Devoted son to Anchises (carrying him out of burning Troy), protective father to Ascanius, grieving widower of Creusa, tragic lover of Dido, and sworn protector of young Pallas.</p>",
				Psychology: "<p>Defined by <i>pietas</i>—reverence toward gods, family, and destiny—yet weighed down by deep melancholy and the human sorrow of empire (<i>sunt lacrimae rerum</i>).</p>",
				Ideas:      "<p>Subordinates personal desire to fate and civic duty, though his final surge of rage upon seeing Pallas' belt on Turnus exposes the fierce human cost of war.</p>",
				LifeBefore: "<p>Trojan prince, son of Anchises and the goddess Venus, survivor of Troy's ten-year siege who lost his wife Creusa during the escape from the burning city.</p>",
				Conflict:   "<p>Must repeatedly sacrifice personal happiness—especially his love for Queen Dido—to fulfill a heavy civic and divine destiny in Italy.</p>",
				Evolution:  "<p>Matures from grieving, storm-tossed exile into a resolute commander and founder-hero, tested to his moral limit in the final duel with Turnus.</p>",
				Ocean:      &model.OceanProfile{Openness: 58, Conscientiousness: 95, Extraversion: 54, Agreeableness: 66, Neuroticism: 52, ConscientiousnessNote: "Supreme Roman pietas—places duty to gods, father, and destiny above personal desire."},
				Keywords:   []string{"aeneas", "trojan chief", "pious prince"},
			},
			{
				Name: "Queen Dido",
				PersonalQA: map[int]string{
					0: "<p>Dido (also called Elissa).</p>", 1: "<p>Royal house of Tyre.</p>",
					2: "<p>Elissa; Founder-Queen of Carthage.</p>", 3: "<p>Female.</p>",
					4: "<p>Early-to-mid 30s.</p>", 5: "<p>Tyre (Phoenicia).</p>",
					6: "<p>Carthage, North Africa.</p>", 7: "<p>Royal Phoenician statecraft, diplomacy, and lawgiving.</p>",
					8: "<p>Founder and sovereign Queen of Carthage.</p>",
					9: "<p>Immense Tyrian treasure rescued from Tyre and growing maritime wealth.</p>",
					10: "<p>A gleaming marble palace overlooking Carthage's rising temples and harbour.</p>",
					11: "<p>Sovereign ruler of the city she founded.</p>",
					12: "<p>Vibrant and commanding until consumed by Juno-and-Venus-induced passion and tragic despair.</p>",
				},
				Physionomy: "<p>Tall, radiant, and regal—compared to Diana striding among her nymphs; wears Tyrian purple, gold-clasped cloak, and coiled golden hair.</p>",
				Behaviors:  "<p>Decisive builder and generous lawgiver who welcomes shipwrecked strangers with royal banquets; once abandoned, speaks with volcanic eloquence before ascending her funeral pyre.</p>",
				Sociology:  "<p>Close to her devoted sister Anna; widowed by her brother Pygmalion's murder of Sychaeus; surrounded by suitors like Iarbas whom she rejected until Aeneas arrived.</p>",
				Psychology: "<p>Regal, magnanimous, proud, and fiercely passionate—trapped by divine manipulation between her sacred oath to Sychaeus and consuming love for Aeneas.</p>",
				Ideas:      "<p>Believes fiercely in hospitality, honour, and civic building—and in her dying curse prophesies an avenger (Hannibal) to ignite the Punic Wars.</p>",
				LifeBefore: "<p>Tyrian princess who outwitted her murderous brother Pygmalion, led her loyal followers across the sea, and founded Carthage on the North African coast.</p>",
				Conflict:   "<p>Caught between her vow of fidelity to her slain husband Sychaeus, her political authority in Carthage, and her doomed passion for Aeneas.</p>",
				Evolution:  "<p>Transforms from poised, visionary ruler into a heartbroken tragic queen who turns silently away from Aeneas even among the shades of the Underworld.</p>",
				Keywords:   []string{"dido", "elissa", "queen"},
			},
			{
				Name: "Turnus",
				PersonalQA: map[int]string{
					0: "<p>Turnus.</p>", 1: "<p>Son of Daunus and the nymph Venilia.</p>",
					2: "<p>Prince of the Rutulians; 'another Achilles' in Italy.</p>", 3: "<p>Male.</p>",
					4: "<p>Twenties (fiery young warrior).</p>", 5: "<p>Ardea, Italy.</p>",
					6: "<p>Ardea and the allied Latin strongholds of Latium.</p>",
					7: "<p>Italian princely martial training.</p>", 8: "<p>Prince and war-leader of the Rutulians.</p>",
					9: "<p>Wealthy Italian prince with chariot, bronze armour, and allied clans.</p>",
					10: "<p>Ancestral Italian citadel of Ardea.</p>", 11: "<p>Hereditary prince.</p>",
					12: "<p>Peak athletic prowess until drained of strength by the Dira fury in the final duel.</p>",
				},
				Physionomy: "<p>Towering, handsome Italian youth topped by a triple-plumed helmet bearing a fire-breathing Chimaera; flashes across the battlefield like a comet.</p>",
				Behaviors:  "<p>Bold, theatrical, and fearless in battle—leaping into the Trojan camp single-handed, vaunting over fallen Pallas, and claiming Pallas' gilded sword-belt as a fateful trophy.</p>",
				Sociology:  "<p>Backed passionately by Queen Amata and his devoted sister, the nymph Juturna; admired by allied warrior Camilla; resents King Latinus' sudden betrothal of Lavinia to Aeneas.</p>",
				Psychology: "<p>Brave, impetuous, proud, and driven by <i>furor</i>—both noble defender of his homeland and tragic pawn of Juno's wrath.</p>",
				Ideas:      "<p>Values personal honour, martial glory, and native Italian independence above imperial prophecies.</p>",
				LifeBefore: "<p>Bold prince of the Rutulians and favoured suitor of Princess Lavinia before the Trojans' ships ever reached the Tiber.</p>",
				Conflict:   "<p>Defends his claimed bride and homeland against Trojan newcomers while whipped into battle-frenzy by the Fury Alecto.</p>",
				Evolution:  "<p>Rises as a dazzling Achilles-like champion before awakening from divine illusions, accepting single combat to spare his people, and falling beneath Aeneas' blade.</p>",
				Keywords:   []string{"turnus", "rutulian"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Anchises", "<p>Aeneas' revered father, carried from burning Troy on his son's shoulders and met again as a guiding shade in Elysium revealing Rome's future.</p>", []string{"anchises"}},
			{"Ascanius (Iulus)", "<p>Aeneas' young son and living emblem of the future Julian line of Rome, showing courage in the defence of the Trojan camp.</p>", []string{"ascanius", "iulus"}},
			{"Venus & Juno", "<p>Opposing Olympian goddesses whose rivalry drives the storms, passions, alliances, and battles of the epic.</p>", []string{"venus", "juno"}},
			{"Pallas & King Evander", "<p>Arcadian allies dwelling on the future site of Rome; young Pallas' death at Turnus' hands seals the poem's tragic climax.</p>", []string{"pallas", "evander"}},
		},
		DefaultPOV:     "3rdOmniscient",
		DefaultPOVChar: -1,
	}
	return installFromBlueprint(ctx, mgr, bp, chapters)
}

// installDraculaSample builds a richly detailed, chronologically dated 1897 epistolary showcase
// of Bram Stoker's Dracula with complete 9-section character sheets, multi-POV chapters, and Revision 2 demo.
func installDraculaSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, "Dracula — 1897 Journal (Sample)", "Bram Stoker", "en-us")
	if err != nil {
		return nil, err
	}

	for _, w := range []string{"Transylvania", "Bistritz", "Carfax", "Whitby", "Nosferatu", "Harker", "Westenra", "Seward", "Holmwood", "Renfield", "szgany", "paprika", "Varna", "Czarina"} {
		_ = projSvc.AddProjectDictionaryWord(ctx, w)
	}

	archSvc := service.NewArchitectureService(mgr)
	_, _ = archSvc.Save(ctx, "premise",
		`<p>When young English solicitor <b>Jonathan Harker</b> travels to Transylvania to finalize a London estate purchase for the enigmatic <b>Count Dracula</b>, he unleashes an ancient vampire upon Victorian England—forcing a small band of friends led by <b>Mina Harker</b> and <b>Professor Van Helsing</b> to race against the dark.</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "fabula",
		`<p><b>Act I — Transylvania (May–June 1897):</b> Jonathan Harker's journals chronicle his eerie journey via Bistritz and the Borgo Pass, his imprisonment inside Castle Dracula, his encounter with the Three Brides, and the Count's fifty boxes of native earth shipped toward England.</p>`+
			`<p><b>Act II — Whitby &amp; London (August–September 1897):</b> The ghost ship <i>Demeter</i> runs aground at Whitby; Lucy Westenra falls under the Count's shadow and becomes the Un-Dead 'Bloofer Lady'; Dr. Seward records Renfield's ominous ravings and summons Van Helsing.</p>`+
			`<p><b>Act III — The Hunt &amp; Borgo Pass (October–November 1897):</b> Mina compiles every diary, letter, and phonograph log into a unified timeline; after Dracula attacks Mina via Renfield's betrayal, the Crew of Light sterilizes Carfax Abbey and pursues the Count's ship to Varna and across the snows of Borgo Pass before sunset on November 6.</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "setting",
		`<p><b>May–November 1897:</b> From the forested Carpathian crags of <b>Castle Dracula</b> and the Golden Krone Hotel in <b>Bistritz</b>, across the North Sea to the cliffside abbey of <b>Whitby</b>, the crumbling chapel of <b>Carfax Abbey</b>, Victorian <b>London</b>, the Black Sea port of <b>Varna</b>, and the frozen mountain road of the <b>Borgo Pass</b>.</p>`,
		model.StatusDone)

	strandSvc := service.NewStrandService(mgr)
	sJournal, _ := strandSvc.Create(ctx, "Jonathan Harker's Transylvania Captivity")
	_, _ = strandSvc.Update(ctx, sJournal.ID, sJournal.Name, `<p>The opening epistolary thread inside Castle Dracula, establishing the Count's powers, limitations, Brides, and London plot.</p>`, model.StatusDone)
	sShadow, _ := strandSvc.Create(ctx, "The Shadow Over Whitby & London")
	_, _ = strandSvc.Update(ctx, sShadow.ID, sShadow.Name, `<p>The arrival of the Demeter, Lucy's tragic transformation, Renfield's prophecy, and Dracula's infiltration of Victorian England.</p>`, model.StatusDone)
	sHunt, _ := strandSvc.Create(ctx, "The Crew of Light & Race to Borgo Pass")
	_, _ = strandSvc.Update(ctx, sHunt.ID, sHunt.Name, `<p>Mina's archival synthesis, Van Helsing's strategy, sanctifying the earth-boxes, the sea chase to Varna, and the final sunset duel.</p>`, model.StatusDone)

	locSvc := service.NewLocationService(mgr)
	locBistritz, _ := locSvc.CreateWithParent(ctx, nil, "Golden Krone Hotel", "Romania", "Transylvania", "Bistritz", "Historic Coaching Inn", "both")
	_, _ = locSvc.UpdateDetails(ctx, locBistritz.ID, service.LocationUpdateInput{
		Location: locBistritz.Location, Nation: locBistritz.Nation, State: locBistritz.State, City: locBistritz.City,
		Coordinates: "47.1325, 24.4961", BuildingPurpose: "Historic Coaching Inn", SettingType: "both",
		HTML: `<p>Old-fashioned inn at the gateway to the Borgo Pass where the landlady urges Jonathan not to go and presses a crucifix around his neck.</p>`, Status: model.StatusDone,
	})
	locCastle, _ := locSvc.CreateWithParent(ctx, nil, "Castle Dracula", "Romania", "Transylvania", "Borgo Pass", "Carpathian Mountain Fortress", "both")
	_, _ = locSvc.UpdateDetails(ctx, locCastle.ID, service.LocationUpdateInput{
		Location: locCastle.Location, Nation: locCastle.Nation, State: locCastle.State, City: locCastle.City,
		Coordinates: "47.2350, 25.0110", BuildingPurpose: "Carpathian Mountain Fortress", SettingType: "both",
		HTML: `<p>Vast ruined fortress perched on a sheer Carpathian precipice—locked doors, no mirrors, three nocturnal Brides, and fifty earth-boxes waiting in the chapel vault.</p>`, Status: model.StatusDone,
	})
	// Sub-location inside Castle Dracula!
	if locVault, err := locSvc.CreateWithParent(ctx, &locCastle.ID, "Ruined Chapel Vault (Fifty Earth-Boxes)", "", "", "", "Subterranean Crypt", "interior"); err == nil {
		_, _ = locSvc.UpdateDetails(ctx, locVault.ID, service.LocationUpdateInput{
			ParentID: &locCastle.ID, Location: locVault.Location, Nation: locVault.Nation, State: locVault.State, City: locVault.City,
			BuildingPurpose: "Subterranean Crypt", SettingType: "interior",
			HTML: `<p>Chilling stone vault deep beneath the castle where Count Dracula rests by day inside great wooden boxes of native Transylvanian earth.</p>`, Status: model.StatusDone,
		})
	}
	locWhitby, _ := locSvc.CreateWithParent(ctx, nil, "Whitby Cliffs & St. Mary's Churchyard", "United Kingdom", "North Yorkshire", "Whitby", "Coastal Abbey & Harbour", "exterior")
	_, _ = locSvc.UpdateDetails(ctx, locWhitby.ID, service.LocationUpdateInput{
		Location: locWhitby.Location, Nation: locWhitby.Nation, State: locWhitby.State, City: locWhitby.City,
		PostalCode: "YO22 4DE", Coordinates: "54.4888, -0.6079", BuildingPurpose: "Coastal Abbey & Harbour", SettingType: "exterior",
		HTML: `<p>Dramatic seaside harbour where the Russian schooner <i>Demeter</i> washes ashore during a midnight tempest beneath the 199 abbey steps.</p>`, Status: model.StatusDone,
	})
	locCarfax, _ := locSvc.CreateWithParent(ctx, nil, "Carfax Abbey & Seward's Asylum", "United Kingdom", "Essex", "Purfleet", "Gothic Stone Estate & Psychiatric Asylum", "both")
	_, _ = locSvc.UpdateDetails(ctx, locCarfax.ID, service.LocationUpdateInput{
		Location: locCarfax.Location, Nation: locCarfax.Nation, State: locCarfax.State, City: locCarfax.City,
		Phone: "020 7946 0897", Coordinates: "51.4810, 0.2370", BuildingPurpose: "Gothic Stone Estate & Psychiatric Asylum", SettingType: "both",
		HTML: `<p>Ancient stone estate with a shadowy medieval chapel purchased by Count Dracula directly adjoining Dr. Seward's lunatic asylum.</p>`, Status: model.StatusDone,
	})
	locLondon, _ := locSvc.CreateWithParent(ctx, nil, "Piccadilly, Hampstead & London Docks", "United Kingdom", "Greater London", "London", "Victorian Metropolis & Shipping Port", "both")
	_, _ = locSvc.UpdateDetails(ctx, locLondon.ID, service.LocationUpdateInput{
		Location: locLondon.Location, Nation: locLondon.Nation, State: locLondon.State, City: locLondon.City,
		Address: "347 Piccadilly", PostalCode: "W1J 7BX", Phone: "020 7946 0189", Coordinates: "51.5090, -0.1357",
		BuildingPurpose: "Victorian Metropolis & Shipping Port", SettingType: "both",
		HTML: `<p>Dracula's urban lairs, Hampstead Heath tombs, and Thames shipping routes bound for the Black Sea port of Varna.</p>`, Status: model.StatusDone,
	})

	// Food & Drink in Dracula (Jonathan Harker famously notes recipes for Mina in Chapter 1!)
	populateSampleFoods(ctx, mgr, []sampleFoodSpec{
		{
			Name:              "Paprika Hendl & Impletata (Harker’s Transylvania Supper)",
			Category:          "Main Dish",
			Origin:            "Klausenburgh & Bistritz, Transylvania",
			SensoryNotes:      "Rich, smoky Hungarian red paprika chicken that leaves you pleasantly thirsty, paired with Golden Mediasch wine",
			StorySignificance: "Jonathan Harker cheerfully jots down '(Mem., get recipe for Mina)'—humanising him as a loving, ordinary Englishman right before the Gothic nightmare closes in.",
			RecipeNotes:       "Brown chicken pieces in butter/lard with diced onions, add 2 tbsp sweet Hungarian paprika, simmer gently in stock with sour cream stirred in off the heat. Serve with buttered egg noodles (nokedli).",
			HTML:              "<p>Bram Stoker opens <i>Dracula</i> with travel food notes—Paprika Hendl, eggplant stuffed with forcemeat (<i>impletata</i>), and Robber Steak—so the reader feels grounded in real life before the wolves howl.</p>",
		},
		{
			Name:              "Robber Steak & Golden Mediasch Wine",
			Category:          "Main Dish",
			Origin:            "Golden Krone Hotel, Bistritz",
			SensoryNotes:      "Skewered bits of bacon, onion, and beef seasoned with red pepper and roasted over an open fire, with crisp golden Transylvanian wine",
			StorySignificance: "Jonathan’s last warm, jovial meal among ordinary mortals before boarding the midnight coach to the Borgo Pass.",
			HTML:              "<p><i>“I had for dinner, or rather supper, a chicken done up some way with red pepper, which was very good but thirsty.”</i></p>",
		},
	})

	charSvc := service.NewCharacterService(mgr)
	mcJonathan, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "Jonathan Harker",
		PersonalQA: map[int]string{
			0: "<p>Jonathan.</p>", 1: "<p>Harker.</p>", 2: "<p>None.</p>", 3: "<p>Male.</p>",
			4: "<p>Mid-twenties (newly qualified solicitor).</p>", 5: "<p>England.</p>",
			6: "<p>Exeter, Devon (later inherits Mr. Hawkins' practice).</p>",
			7: "<p>Articled clerkship and full qualification as an English solicitor.</p>",
			8: "<p>Solicitor specializing in real-estate conveyancing.</p>",
			9: "<p>Modest middle-class clerk who rises to comfortable independence after Mr. Hawkins' bequest.</p>",
			10: "<p>A modest Victorian English home in Exeter shared with Mina after their marriage.</p>",
			11: "<p>Inherits Mr. Hawkins' house and legal business.</p>",
			12: "<p>Suffers severe brain fever after escaping Castle Dracula; his hair turns prematurely white at the temples during the hunt.</p>",
		},
		Physionomy: "<p>Earnest, athletic young Victorian Englishman whose once-dark hair streaks white overnight after sighting a rejuvenated Count Dracula on Piccadilly.</p>",
		Behaviors:  "<p>Methodical note-taker who writes in Pitman shorthand, notes culinary recipes for Mina even while travelling through Transylvania, and climbs sheer castle walls when cornered.</p>",
		Sociology:  "<p>Deeply devoted to his fiancée and later wife Mina; loyal protégé to Mr. Peter Hawkins; forms an unbreakable brotherhood with Seward, Arthur, Quincey, and Van Helsing.</p>",
		Psychology: "<p>Rational, conscientious, and brave under terrifying pressure; uses structured journaling to cling to sanity inside Castle Dracula, then channels trauma into steely resolve.</p>",
		Ideas:      "<p>Conventional Church of England believer whose Victorian scepticism gives way to hard-won conviction in the reality of ancient evil and redemptive courage.</p>",
		LifeBefore: "<p>Trained diligently under Exeter solicitor Peter Hawkins, recently qualified, and eagerly anticipating his marriage to Mina Murray before taking the Transylvania assignment.</p>",
		Conflict:   "<p>Escapes Castle Dracula broken by terror and brain fever, yet must confront his deepest trauma to save Mina from Dracula's blood-bond.</p>",
		Evolution:  "<p>Grows from naive young clerk trapped in a Gothic nightmare into the resolute hunter who strikes the decisive blow at Borgo Pass.</p>",
	})

	mcDracula, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "Count Dracula",
		PersonalQA: map[int]string{
			0: "<p>Vlad (addressed strictly as Count Dracula).</p>", 1: "<p>Dracula (House of the Dragon, Székely boyar lineage).</p>",
			2: "<p>The Un-Dead, Nosferatu, 'the Master' (by Renfield), Count De Ville (shipping alias).</p>",
			3: "<p>Male.</p>", 4: "<p>Over four hundred years old; visibly grows younger as he feeds in London.</p>",
			5: "<p>Transylvania, Carpathian Mountains.</p>",
			6: "<p>Castle Dracula (Borgo Pass); establishes forward lairs at Carfax Abbey and Piccadilly in London.</p>",
			7: "<p>Master of medieval warfare, languages, alchemy (rumoured alumnus of the Scholomance), and modern English law and railway timetables.</p>",
			8: "<p>Former Székely voivode and warlord; immortal vampire predator.</p>",
			9: "<p>Hoards centuries-old gold coins from across Europe inside his castle vaults.</p>",
			10: "<p>A vast ruined Carpathian mountain fortress and decaying medieval stone chapels.</p>",
			11: "<p>Owns Castle Dracula, Carfax Abbey, and several London properties in freehold.</p>",
			12: "<p>Un-Dead: strength of twenty men, commands wolves, mist, and bats, yet helpless in daylight and bound to native Transylvanian soil.</p>",
		},
		Physionomy: "<p>Tall, aquiline, dressed wholly in black without a single speck of colour. Heavy white moustache (turning iron-grey as he rejuvenates), pale icy hands with hairs in the centre of the palms, pointed ears, and gleaming sharp white canines.</p>",
		Behaviors:  "<p>Impeccably aristocratic host who prepares his own table, casts no mirror reflection, crawls face-down along vertical stone walls like a lizard, and speaks formal, archaic English with fierce pride in his warrior ancestors.</p>",
		Sociology:  "<p>Commands the Three Brides, local Szgany hauliers, and wolves of the pass, yet remains profoundly solitary—viewing mortals as prey or pawns rather than peers.</p>",
		Psychology: "<p>Calculating, megalomaniacal, patient across centuries, yet possessed of what Van Helsing diagnoses as a 'child-brain'—rigidly repeating proven habits once his schemes are disrupted.</p>",
		Ideas:      "<p>Worshipper of power, bloodline, and conquest; studies London maps, shipping directories, and banking laws to turn the world's greatest imperial metropolis into his new hunting ground.</p>",
		LifeBefore: "<p>Fierce 15th-century Székely general and noble who fought Ottoman armies across the Danube before crossing into undeath.</p>",
		Conflict:   "<p>Seeks new blood and dominion in the bustling heart of modern London, only to be outmanoeuvred by the combined modern technology and solidarity of the Crew of Light.</p>",
		Evolution:  "<p>Moves from seemingly omnipotent predator in Transylvania and London to cornered fugitive racing back to his Carpathian lair—finding a brief look of peace only in the instant of his destruction.</p>",
		Ocean:      &model.OceanProfile{Openness: 74, Conscientiousness: 88, Extraversion: 36, Agreeableness: 5, Neuroticism: 62, ConscientiousnessNote: "Studies London timetables, banking laws, and estates with centuries of patience.", AgreeablenessNote: "Predatory aristocrat who views mortals strictly as pawns or prey."},
	})

	mcMina, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "Mina Harker (Murray)",
		PersonalQA: map[int]string{
			0: "<p>Wilhelmina (Mina).</p>", 1: "<p>Murray (married name: Harker).</p>",
			2: "<p>Mina; praised by Van Helsing as having 'a man's brain and a woman's heart'.</p>",
			3: "<p>Female.</p>", 4: "<p>Early-to-mid twenties.</p>", 5: "<p>England.</p>",
			6: "<p>Exeter, Devon (temporarily Whitby, Purfleet, and on the Continental pursuit).</p>",
			7: "<p>Educated assistant schoolmistress trained in shorthand, typewriting, and railway logistics.</p>",
			8: "<p>Assistant schoolmistress, archivist, and strategic intelligence coordinator of the Crew of Light.</p>",
			9: "<p>Self-supporting working woman; shares Jonathan's modest inheritance later in the story.</p>",
			10: "<p>Comfortable Victorian townhouse in Exeter.</p>", 11: "<p>Owned with Jonathan after Mr. Hawkins' death.</p>",
			12: "<p>Energetic and resilient until Dracula forces his blood upon her, leaving a Sacred Wafer scar on her forehead until his destruction.</p>",
		},
		Physionomy: "<p>Composed, bright-eyed young Englishwoman with practical Victorian attire; after Dracula's assault, bears a crimson burn mark on her forehead that vanishes the instant the Count dies.</p>",
		Behaviors:  "<p>Relentlessly organised—transcribes shorthand diaries, wax phonograph cylinders, and newspaper clippings into triplicate typed dossiers, memorizes Bradshaw's train timetables, and comforts grieving friends with calm empathy.</p>",
		Sociology:  "<p>Devoted wife to Jonathan, loving best friend to Lucy Westenra, and the emotional and intellectual anchor uniting Van Helsing, Seward, Arthur, and Quincey.</p>",
		Psychology: "<p>Sharp-minded, compassionate, courageous, and astonishingly level-headed—even insisting the men promise to kill her if she turns, and even expressing pity for Dracula's trapped soul.</p>",
		Ideas:      "<p>Embraces modern tools (typewriters, carbon paper, telegraphs, trains) alongside deep Christian faith and unwavering friendship.</p>",
		LifeBefore: "<p>Orphaned young woman who built an independent career as an assistant schoolmistress while mastering shorthand and typewriting to assist Jonathan's future legal practice.</p>",
		Conflict:   "<p>Infected by Dracula's blood-baptism and threatened with becoming Un-Dead herself, she refuses to be sidelined and turns the psychic tether into the hunters' compass.</p>",
		Evolution:  "<p>Evolves from anxious fiancée waiting in Whitby into the indispensable strategist who deduces Dracula's sea route to Varna and guides the hunters straight to his carriage before sunset.</p>",
		Ocean:      &model.OceanProfile{Openness: 82, Conscientiousness: 96, Extraversion: 58, Agreeableness: 88, Neuroticism: 32, ConscientiousnessNote: "Compiles shorthand diaries, phonograph logs, and train timetables into master timelines."},
	})

	mcVanHelsing, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "Prof. Abraham Van Helsing",
		PersonalQA: map[int]string{
			0: "<p>Abraham.</p>", 1: "<p>Van Helsing.</p>",
			2: "<p>'The Professor', 'Friend John's mentor'.</p>", 3: "<p>Male.</p>",
			4: "<p>Late fifties to sixties.</p>", 5: "<p>Amsterdam, Netherlands.</p>",
			6: "<p>Amsterdam (frequently crossing the Channel to London at Dr. Seward's call).</p>",
			7: "<p>M.D., D.Ph., D.Lit., lawyer, metaphysician, and polymath scholar.</p>",
			8: "<p>Physician, medical professor, philosopher, and expert on obscure maladies and vampire lore.</p>",
			9: "<p>Financially independent and internationally respected scholar.</p>",
			10: "<p>Scholarly home and study in Amsterdam.</p>", 11: "<p>Owns his home and extensive library.</p>",
			12: "<p>Sturdy, tireless energy despite long nights of vigils and Continental rail travel.</p>",
		},
		Physionomy: "<p>Medium build, broad shoulders, square jaw, bushy eyebrows over piercing dark-blue eyes, and a high forehead crowned with reddish-grey hair.</p>",
		Behaviors:  "<p>Speaks emphatic, colourful English shaped by Dutch syntax; alternates between clinical precision, sudden bursts of eccentric laughter to release unbearable tension, and solemn reverence when preparing garlic, crucifixes, and the Sacred Host.</p>",
		Sociology:  "<p>Mentor and dear friend to Dr. John Seward (who once sucked poison from his wound); privately bears the sorrow of a wife lost to madness and a deceased son.</p>",
		Psychology: "<p>Open-minded scientist willing to accept evidence beyond rigid Victorian materialism ('there are always mysteries in life'), fiercely protective, courageous, and deeply humane.</p>",
		Ideas:      "<p>Unites empirical medicine, forensic deduction, folklore, and devout Catholic faith—believing that humility before the unknown is the true mark of wisdom.</p>",
		LifeBefore: "<p>Built a storied career in Amsterdam as physician, legal scholar, and philosopher while enduring private family tragedy that deepened his compassion for the afflicted.</p>",
		Conflict:   "<p>Must persuade skeptical modern gentlemen to believe in an ancient monster before Lucy's soul and Mina's life are lost forever.</p>",
		Evolution:  "<p>Moves from secretive solo consultant trying to save Lucy to commander of a united crusade—personally destroying the Three Brides inside Castle Dracula's vault.</p>",
	})

	scLucy, _ := charSvc.CreateSecondary(ctx, "Lucy Westenra")
	_, _ = charSvc.UpdateSecondary(ctx, scLucy.ID, scLucy.Name, `<p>Mina's radiant, warm-hearted best friend in Whitby, courted in a single day by Arthur Holmwood, Dr. Seward, and Quincey Morris. Targeted first by Count Dracula during her sleepwalking, she undergoes a heartbreaking decline and becomes the nocturnal 'Bloofer Lady' before being granted peace.</p>`, model.StatusDone)
	scSeward, _ := charSvc.CreateSecondary(ctx, "Dr. John Seward")
	_, _ = charSvc.UpdateSecondary(ctx, scSeward.ID, scSeward.Name, `<p>Earnest young asylum director at Purfleet recording clinical diaries on wax phonograph cylinders. Devoted suitor to Lucy, Van Helsing's former student, and observer of Renfield's prophetic ravings.</p>`, model.StatusDone)
	scRenfield, _ := charSvc.CreateSecondary(ctx, "R. M. Renfield")
	_, _ = charSvc.UpdateSecondary(ctx, scRenfield.ID, scRenfield.Name, `<p>Zoophagous patient at Seward's asylum who consumes flies, spiders, and sparrows believing 'the blood is the life!' Drawn into Dracula's thrall, he invites the Count inside the asylum—only to rebel at the last moment to try to save Mina.</p>`, model.StatusDone)
	scArthurQuincey, _ := charSvc.CreateSecondary(ctx, "Arthur Holmwood & Quincey Morris")
	_, _ = charSvc.UpdateSecondary(ctx, scArthurQuincey.ID, scArthurQuincey.Name, `<p>Arthur Holmwood (Lord Godalming), Lucy's grieving fiancé who funds the expedition, and Quincey P. Morris, the fearless Texan adventurer who gives his life striking the fatal bowie-knife blow at Borgo Pass.</p>`, model.StatusDone)

	refJon := model.CharacterRef{Kind: "main", ID: mcJonathan.ID}
	refDrac := model.CharacterRef{Kind: "main", ID: mcDracula.ID}
	refMina := model.CharacterRef{Kind: "main", ID: mcMina.ID}
	refVH := model.CharacterRef{Kind: "main", ID: mcVanHelsing.ID}
	refLucy := model.CharacterRef{Kind: "secondary", ID: scLucy.ID}
	refSew := model.CharacterRef{Kind: "secondary", ID: scSeward.ID}
	refRenf := model.CharacterRef{Kind: "secondary", ID: scRenfield.ID}
	refAQ := model.CharacterRef{Kind: "secondary", ID: scArthurQuincey.ID}

	type dracScene struct {
		title      string
		html       string
		locID      int64
		povType    string
		povCharID  int64
		povKind    string
		chars      []model.CharacterRef
		strands    []int64
		sceneTime  string
		addDemoRev bool
	}
	type dracChapter struct {
		title  string
		reason string
		notes  string
		scenes []dracScene
	}

	plan := []dracChapter{
		{
			title:  "Jonathan Harker's Journal — Bistritz & Borgo Pass",
			reason: "<p>Open the novel with exact calendar timestamps and creeping Carpathian dread before crossing into the Count's domain.</p>",
			notes:  "<p>Tip: Try switching to the <b>Dracula Classic</b> or <b>Alucard Classic</b> theme in Settings while exploring Jonathan Harker's Transylvania entries!</p>",
			scenes: []dracScene{
				{
					title: "3 May — Bistritz (Golden Krone Hotel)",
					html: `<p><i>3 May. Bistritz.</i>—Left Munich at 8:35 P.M., on 1st May, arriving at Vienna early next morning; should have arrived at 6:46, but train was an hour late. Buda-Pesth seems a wonderful place, from the glimpse which I got of it from the train and the little I could walk through the streets.</p>` +
						`<p>The impression I had was that we were leaving the West and entering the East; the most western of splendid bridges over the Danube, which is here of noble width and depth, took us among the traditions of Turkish rule.</p>` +
						`<p>I had for dinner, or rather supper, a chicken done up some way with red pepper, which was very good but thirsty. <i>(Mem., get recipe for Mina.)</i> I asked the waiter, and he said it was called “paprika hendl,” and that, as it was a national dish, I should be able to get it anywhere along the Carpathians.</p>`,
					locID: locBistritz.ID, povType: "1stOnMajor", povCharID: mcJonathan.ID, povKind: "main",
					chars: []model.CharacterRef{refJon}, strands: []int64{sJournal.ID}, sceneTime: "1897-05-03T20:35",
				},
				{
					title: "4 May — Eve of St. George's Day & the Blue Flames",
					html: `<p><i>4 May.</i>—I found that my landlord had got a letter from the Count, directing him to secure the best place on the coach for me; but on making inquiries as to details he seemed somewhat reticent, and pretended that he could not understand my German.</p>` +
						`<p>Just before I was leaving, the old lady came up to my room and said in a very hysterical way: “Must you go? Oh! young Herr, must you go? Do you know what day it is? It is the eve of St. George’s Day. Do you not know that to-night, when the clock strikes midnight, all the evil things in the world will have full sway?” She then rose and dried her eyes, and taking a crucifix from her neck offered it to me.</p>` +
						`<p>At the Borgo Pass, a calèche with four coal-black horses swept out of the dark; wolves howled in a ring around us as blue flames flickered beside the mountain road.</p>`,
					locID: locBistritz.ID, povType: "1stOnMajor", povCharID: mcJonathan.ID, povKind: "main",
					chars: []model.CharacterRef{refJon, refDrac}, strands: []int64{sJournal.ID}, sceneTime: "1897-05-04T23:30",
				},
			},
		},
		{
			title:  "Prisoner of Castle Dracula",
			reason: "<p>Reveal Dracula's supernatural nature step by step—no reflection, the Three Brides, crawling down the sheer stone wall, and the fifty boxes of earth.</p>",
			notes:  "<p>Scene 1 includes a cloned Revision 2 so you can test switching revisions in the editor toolbar.</p>",
			scenes: []dracScene{
				{
					title: "5 May — Welcome to My House",
					html: `<p><i>5 May. The Castle.</i>—Within, stood a tall old man, clean shaven save for a long white moustache, and clad in black from head to foot, without a single speck of colour about him anywhere.</p>` +
						`<p>“Welcome to my house! Enter freely and of your own will!” He made no motion of stepping to meet me, but stood like a statue, as though his gesture of welcome had fixed him into stone. As I stepped across the threshold, his hand grasped mine with a strength which made me wince, an effect which was not lessened by the fact that it seemed as cold as ice—more like the hand of a dead than a living man.</p>` +
						`<p>Later, as the wolves howled outside the battlements, his eyes blazed red and he smiled: “Listen to them—the children of the night. What music they make!”</p>`,
					locID: locCastle.ID, povType: "1stOnMajor", povCharID: mcJonathan.ID, povKind: "main",
					chars: []model.CharacterRef{refJon, refDrac}, strands: []int64{sJournal.ID}, sceneTime: "1897-05-05T02:00",
					addDemoRev: true,
				},
				{
					title: "8 May — The Shaving Glass & Locked Doors",
					html: `<p><i>8 May.</i>—I hung my shaving-glass by the window, and was just beginning to shave. Suddenly I felt a hand on my shoulder, and heard the Count’s voice saying to me, “Good-morning.” I started, for it amazed me that I had not seen him, since the reflection of the glass covered the whole room behind me.</p>` +
						`<p>In starting I had cut myself slightly, and the blood was trickling over my chin. When the Count saw my face, his eyes blazed with a sort of demoniac fury, and he suddenly made a grab at my throat. His hand touched the string of beads which held the crucifix, and in an instant his fury passed.</p>` +
						`<p>I tried every door in the castle. Every single one is locked and bolted. <b>The castle is a veritable prison, and I am a prisoner!</b></p>`,
					locID: locCastle.ID, povType: "1stOnMajor", povCharID: mcJonathan.ID, povKind: "main",
					chars: []model.CharacterRef{refJon, refDrac}, strands: []int64{sJournal.ID}, sceneTime: "1897-05-08T08:00",
				},
				{
					title: "15 May — The Three Brides in the Moonlight",
					html: `<p><i>15 May, night.</i>—Disobeying the Count's warning, I wandered into the older south wing where the moonlight poured through tall leaded windows and fell asleep on an antique couch.</p>` +
						`<p>I awoke to see three young ladies standing in the silver light—two dark with piercing eyes, one fair with golden wavy hair and ruby lips. They whispered over me with a wicked, burning languor, until the door burst open and the Count hurled them back in blazing fury: “How dare you touch him, any of you? This man belongs to me!”</p>`,
					locID: locCastle.ID, povType: "1stOnMajor", povCharID: mcJonathan.ID, povKind: "main",
					chars: []model.CharacterRef{refJon, refDrac}, strands: []int64{sJournal.ID}, sceneTime: "1897-05-15T23:45",
				},
				{
					title: "30 June — The Vault of Fifty Earth-Boxes",
					html: `<p><i>30 June, morning.</i>—Climbing down the outer stone face of the precipice, I reached the ruined chapel vault. There lay the Count inside one of the great wooden boxes filled with freshly dug earth—looking younger, his hair iron-grey and his lips crimson.</p>` +
						`<p>The Szgany are already loading the fifty boxes onto wagons bound for Varna and the sea. I am alone in the castle with those awful women. Good-bye, all! Mina!</p>`,
					locID: locCastle.ID, povType: "1stOnMajor", povCharID: mcJonathan.ID, povKind: "main",
					chars: []model.CharacterRef{refJon, refDrac}, strands: []int64{sJournal.ID, sShadow.ID}, sceneTime: "1897-06-30T06:00",
				},
			},
		},
		{
			title:  "The Demeter at Whitby",
			reason: "<p>Shift POV to Mina Murray in England as the Count's ship crashes into Whitby Harbour during a violent storm and Lucy falls under his spell.</p>",
			scenes: []dracScene{
				{
					title: "8 August — The Ghost Ship Runs Aground",
					html: `<p><i>8 August (Mina Murray's Journal).</i>—A tremendous storm broke over Whitby at midnight. Out of the fog bank rushed a Russian schooner, the <i>Demeter</i> of Varna, steering straight between the piers with a dead captain lashed to the wheel and a crucifix bound to his wrists.</p>` +
						`<p>The instant the keel grated on the sand, an immense black dog sprang from the deck onto the shore and bounded up the 199 stone steps toward St. Mary's churchyard. The ship's cargo manifest listed only one item: fifty great wooden boxes of common earth consigned to a solicitor in Whitby.</p>`,
					locID: locWhitby.ID, povType: "1stOnMajor", povCharID: mcMina.ID, povKind: "main",
					chars: []model.CharacterRef{refMina, refLucy, refDrac}, strands: []int64{sShadow.ID}, sceneTime: "1897-08-08T00:30",
				},
				{
					title: "11 August — Sleepwalking on the East Cliff",
					html: `<p><i>11 August, 3 a.m.</i>—Woke to find Lucy's bed empty and the street door unlatched. I ran barefoot up the cliff steps to our favorite seat in the churchyard. Against the crescent moon I saw a tall dark figure bending over Lucy’s white gown; when I called out, it vanished, leaving two tiny crimson pin-pricks upon her throat.</p>`,
					locID: locWhitby.ID, povType: "1stOnMajor", povCharID: mcMina.ID, povKind: "main",
					chars: []model.CharacterRef{refMina, refLucy, refDrac}, strands: []int64{sShadow.ID}, sceneTime: "1897-08-11T03:00",
				},
			},
		},
		{
			title:  "Lucy Westenra & the Un-Dead of Hampstead",
			reason: "<p>Show Van Helsing's desperate medical and folkloric battle to save Lucy, culminating in the churchyard confrontation that proves Dracula's reality to the hunters.</p>",
			scenes: []dracScene{
				{
					title: "18 September — Garlic Flowers & the Shattered Window",
					html: `<p><i>18 September (Dr. Seward's Phonograph Diary).</i>—Professor Van Helsing braided wreaths of garlic blossom around Lucy’s room and bade us watch until dawn. Yet a huge grey wolf hurled itself through the tall drawing-room pane, shattering the glass in a roar of wind, and before we could bar the doors the shadow had struck its final blow.</p>`,
					locID: locLondon.ID, povType: "1stOnMajor", povCharID: scSeward.ID, povKind: "secondary",
					chars: []model.CharacterRef{refSew, refVH, refLucy, refAQ, refDrac}, strands: []int64{sShadow.ID}, sceneTime: "1897-09-18T02:00",
				},
				{
					title: "29 September — The Tomb in Hampstead Churchyard",
					html: `<p><i>29 September (Dr. Seward's Diary).</i>—Children on Hampstead Heath have been found wandering pale at dusk, whispering of a 'bloofer lady'. Tonight Van Helsing led Arthur, Quincey, and me to the Westenra vault—and when the white figure glided back through the yew trees with eyes like hell-fire, not one of us doubted anymore. Before dawn, Arthur drove the stake home and saw the true, peaceful Lucy return to her face at last.</p>`,
					locID: locLondon.ID, povType: "1stOnMajor", povCharID: scSeward.ID, povKind: "secondary",
					chars: []model.CharacterRef{refSew, refVH, refLucy, refAQ}, strands: []int64{sShadow.ID, sHunt.ID}, sceneTime: "1897-09-29T01:30",
				},
			},
		},
		{
			title:  "Carfax Abbey & the Council of War",
			reason: "<p>Unite Van Helsing, Seward, Arthur, Quincey, Jonathan, and Mina as they piece together the diaries, suffer Dracula's counterstrike through Renfield, and purge Carfax Abbey.</p>",
			scenes: []dracScene{
				{
					title: "1 October — Renfield's Warning & the Baptism of Blood",
					html: `<p><i>1 October (Dr. Seward's Diary).</i>—Renfield begged to be released before nightfall, warning that 'the Master is at hand'—yet too late we realised he had already invited the Count across the asylum threshold. Breaking down Jonathan and Mina's door, we found Jonathan locked in a supernatural stupor and the Count forcing Mina to drink from his opened breast before vanishing in swirling mist.</p>`,
					locID: locCarfax.ID, povType: "1stOnMajor", povCharID: scSeward.ID, povKind: "secondary",
					chars: []model.CharacterRef{refSew, refVH, refRenf, refMina, refJon, refDrac}, strands: []int64{sShadow.ID, sHunt.ID}, sceneTime: "1897-10-01T23:00",
				},
				{
					title: "3 October — Sanctifying the Earth-Boxes",
					html: `<p><i>3 October (Mina Harker's Journal).</i>—I have typed out Jonathan’s shorthand journal, Dr. Seward’s wax cylinders, and all our letters in strict chronological order. Armed with our combined timeline, Jonathan, Arthur, Quincey, Dr. Seward, and Professor Van Helsing entered the dark vault of Carfax Abbey by lantern-light to lay the Sacred Wafer in every box of Transylvanian soil—forcing the Count to flee London with his single remaining box.</p>`,
					locID: locCarfax.ID, povType: "1stOnMajor", povCharID: mcMina.ID, povKind: "main",
					chars: []model.CharacterRef{refMina, refJon, refVH, refSew, refAQ, refDrac}, strands: []int64{sHunt.ID}, sceneTime: "1897-10-03T19:00",
				},
			},
		},
		{
			title:  "Race to Varna & Borgo Pass",
			reason: "<p>Use Mina's hypnotic link and railway timetables to track the Czarina Catherine across Europe and bring every character to a breathless climax against the setting sun in Transylvania.</p>",
			scenes: []dracScene{
				{
					title: "24 October — Hypnosis & the Czarina Catherine",
					html: `<p><i>24 October (Mina Harker's Journal).</i>—At sunrise and sunset, when the Count's power ebbs, Professor Van Helsing puts me under hypnosis. Through his dark link I hear the lapping of water against wooden ribs, the creak of canvas, and the wash of waves—the Count has escaped aboard the <i>Czarina Catherine</i> bound for the Black Sea! Comparing shipping telegraphs and Continental rail charts, we race overland by Orient Express to cut him off before he reaches his castle.</p>`,
					locID: locLondon.ID, povType: "1stOnMajor", povCharID: mcMina.ID, povKind: "main",
					chars: []model.CharacterRef{refMina, refJon, refVH, refSew, refAQ}, strands: []int64{sHunt.ID}, sceneTime: "1897-10-24T06:30",
				},
				{
					title: "6 November — Before Sunset at Castle Dracula",
					html: `<p><i>6 November (Mina Harker's Journal).</i>—Snow sweeps down the Borgo Pass as the red disk of the sun sinks toward the Carpathian ridge. Below us, the Szgany gallop furiously toward the castle gates bearing the Count’s final earth-box.</p>` +
						`<p>Jonathan and Quincey spur their horses into the ring of gypsies, pry open the great pine lid, and—just as the last rim of sunlight touches the peaks—Jonathan’s Kukri knife flashes at the throat while Quincey’s bowie knife plunges into the heart. In a single breath, the whole body crumbles into dust, the crimson scar vanishes from my forehead, and a look of peace settles where only terror had reigned.</p>`,
					locID: locCastle.ID, povType: "1stOnMajor", povCharID: mcMina.ID, povKind: "main",
					chars: []model.CharacterRef{refMina, refJon, refVH, refSew, refAQ, refDrac}, strands: []int64{sHunt.ID, sJournal.ID}, sceneTime: "1897-11-06T16:15",
				},
			},
		},
	}

	chSvc := service.NewChapterService(mgr)
	sceneSvc := service.NewSceneService(mgr)
	for _, chSpec := range plan {
		ch, err := chSvc.Create(ctx, chSpec.title)
		if err != nil {
			return nil, err
		}
		_, _ = chSvc.SaveReason(ctx, ch.ID, chSpec.reason, model.StatusDone)
		if chSpec.notes != "" {
			_, _ = chSvc.SaveNotes(ctx, ch.ID, chSpec.notes)
		}
		for _, scSpec := range chSpec.scenes {
			sc, err := sceneSvc.Create(ctx, ch.ID, scSpec.title)
			if err != nil {
				return nil, err
			}
			if _, err := sceneSvc.SaveActiveContent(ctx, sc.ID, scSpec.html, model.StatusDone); err != nil {
				return nil, err
			}
			lid := scSpec.locID
			pid := scSpec.povCharID
			_, _ = sceneSvc.UpdateActiveTags(ctx, sc.ID, service.SceneTagsInput{
				LocationID:       &lid,
				POVType:          scSpec.povType,
				POVCharacterKind: scSpec.povKind,
				POVCharacterID:   &pid,
				SceneTime:        scSpec.sceneTime,
				TimeGregorian:    true,
				CharacterRefs:    scSpec.chars,
				StrandIDs:        scSpec.strands,
			})
			if scSpec.addDemoRev {
				_, _ = sceneSvc.CreateRevision(ctx, sc.ID)
			}
		}
	}

	return meta, nil
}
