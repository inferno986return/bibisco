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

// Catalog returns all 6 bundled public-domain sample projects in gallery display order.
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
			Highlights:  "Full story bible, character interviews, 1st-person minor POV, Revision 2 demo, and Regex search.",
		},
		{
			ID:          "dracula",
			Title:       "Dracula (1897 Journal Edition)",
			Author:      "Bram Stoker (1897)",
			Category:    "Epistolary Gothic",
			Badge:       "Multi-POV Showcase",
			Stats:       "5 Chapters · 10 Dated Entries",
			Description: "Jonathan Harker, Mina Murray, and Dr. Seward's dated 1897 journals from Castle Dracula to Whitby, Carfax Abbey, and Borgo Pass.",
			Highlights:  "Multi-POV epistolary structure, character & location matrices, and a natural pairing for the Dracula & Alucard themes.",
		},
		{
			ID:          "carmilla",
			Title:       "Carmilla",
			Author:      "J. Sheridan Le Fanu (1872)",
			Category:    "Gothic Fiction",
			Badge:       "Full Unabridged",
			Stats:       "17 Chapters · ~28k words",
			Description: "Before Dracula, Le Fanu's atmospheric vampire novella set in a lonely Styrian schloss haunted by a mysterious nocturnal guest.",
			Highlights:  "Prologue + 16 chapters with auto-tagged character & location matrices, Gothic strands, and Styrian settings.",
		},
		{
			ID:          "macbeth",
			Title:       "Macbeth",
			Author:      "William Shakespeare (c. 1606)",
			Category:    "Stage Play",
			Badge:       "5 Acts · 28 Scenes",
			Stats:       "5 Acts · 28 Scenes · ~18k words",
			Description: "The Scottish play in full five-act dramatic structure: prophecy, regicide, vaulting ambition, and unraveling conscience.",
			Highlights:  "Showcases multi-scene chapter organization (Acts as Chapters, Scenes as Scenes) and dramatic character appearance tracking.",
		},
		{
			ID:          "matthew",
			Title:       "The Gospel of Matthew (WEB)",
			Author:      "World English Bible (Public Domain)",
			Category:    "Scripture",
			Badge:       "Full 28 Chapters",
			Stats:       "28 Chapters · ~24k words",
			Description: "Complete public-domain World English Bible text of the Gospel of Matthew with numbered verses and thematic narrative strands.",
			Highlights:  "Demonstrates long-form 28-chapter structure, verse-level Regex search (e.g. \\b\\d+\\b), and geographic location tracking.",
		},
		{
			ID:          "aeneid",
			Title:       "The Aeneid",
			Author:      "Virgil (trans. John Dryden)",
			Category:    "Epic Poem",
			Badge:       "Full 12 Books",
			Stats:       "12 Books · ~110k words",
			Description: "Virgil's monumental Roman epic following Aeneas from the ashes of Troy through Carthage and the Underworld to Latium.",
			Highlights:  "Novel-length stress test (~110,000 words) for fast SQLite performance, project-wide RE2 Regex search, and DOCX/Markdown export.",
		},
	}
}

// Install installs the requested sample project by ID into the user's projects directory and opens it.
func Install(ctx context.Context, mgr *service.Manager, id string) (*model.ProjectMeta, error) {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "bartleby":
		return InstallBartlebySample(ctx, mgr)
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

type sampleBlueprint struct {
	ProjectTitle string
	Author       string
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
	MainChars []struct {
		Name, LifeBefore, Conflict, Evolution, Psych string
		Keywords                                     []string
	}
	SecChars []struct {
		Name, Desc string
		Keywords   []string
	}
	DefaultPOV     string
	DefaultPOVChar int // index into MainChars, -1 for none
	BaseDate       time.Time
	DateStepDays   int
}

func installFromBlueprint(ctx context.Context, mgr *service.Manager, bp sampleBlueprint, chapters []rawSampleChapter) (*model.ProjectMeta, error) {
	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, bp.ProjectTitle, bp.Author, "en-us")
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
		loc, err := locSvc.Create(ctx, l.Name, l.Nation, l.State, l.City)
		if err == nil {
			_, _ = locSvc.Update(ctx, loc.ID, loc.Location, loc.Nation, loc.State, loc.City, l.Desc, model.StatusDone)
			locIDs[i] = loc.ID
		}
	}

	charSvc := service.NewCharacterService(mgr)
	mainIDs := make([]int64, len(bp.MainChars))
	for i, mc := range bp.MainChars {
		c, err := charSvc.CreateMain(ctx, mc.Name)
		if err == nil {
			mainIDs[i] = c.ID
			if mc.Psych != "" {
				_ = charSvc.SaveMainInterviewFreeText(ctx, c.ID, "psychology", true, mc.Psych, model.StatusDone)
			}
			if mc.LifeBefore != "" {
				_, _ = charSvc.SaveMainNarrativeSection(ctx, c.ID, "lifebeforestorybeginning", mc.LifeBefore, model.StatusDone)
			}
			if mc.Conflict != "" {
				_, _ = charSvc.SaveMainNarrativeSection(ctx, c.ID, "conflict", mc.Conflict, model.StatusDone)
			}
			if mc.Evolution != "" {
				_, _ = charSvc.SaveMainNarrativeSection(ctx, c.ID, "evolutionduringthestory", mc.Evolution, model.StatusDone)
			}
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
		_, _ = chSvc.SaveReason(ctx, ch.ID, fmt.Sprintf("<p>Narrative progression for <b>%s</b>.</p>", rch.Title), model.StatusDone)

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
		MainChars: []struct {
			Name, LifeBefore, Conflict, Evolution, Psych string
			Keywords                                     []string
		}{
			{
				Name:       "Laura",
				LifeBefore: "<p>Raised by her retired English father in a remote Styrian castle after her mother's early death.</p>",
				Conflict:   "<p>Torn between fascination and growing terror toward her enigmatic guest as her own vitality drains away.</p>",
				Evolution:  "<p>Moves from sheltered innocence to hard-won survival, forever haunted by the memory of Carmilla's footstep.</p>",
				Psych:      "<p>Imaginative, affectionate, observant, yet deeply lonely in her forest seclusion.</p>",
				Keywords:   []string{"laura", "i ", "my father", "dream"},
			},
			{
				Name:       "Carmilla (Mircalla, Countess Karnstein)",
				LifeBefore: "<p>Centuries-old Styrian noblewoman reborn in undeath under anagrammatic names (Mircalla, Millarca, Carmilla).</p>",
				Conflict:   "<p>Driven by predatory obsession and bound by strict vampire laws—including her name's letters and her hidden tomb.</p>",
				Evolution:  "<p>Shifts from languid, tender guest to cornered revenant unmasked by General Spielsdorf and Baron Vordenburg.</p>",
				Psych:      "<p>Languid, fiercely passionate, secretive, and deeply averse to hymns and funeral prayers.</p>",
				Keywords:   []string{"carmilla", "mircalla", "millarca"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Laura's Father", "<p>Kind-hearted retired Austrian service widower, initially skeptical of supernatural explanations.</p>", []string{"father", "papa"}},
			{"General Spielsdorf", "<p>Grief-stricken family friend whose ward Bertha Rheinfeldt fell victim to 'Millarca'.</p>", []string{"general", "spielsdorf", "bertha"}},
			{"Madame Perrodon & Mademoiselle De Lafontaine", "<p>Laura's affectionate French and Swiss governesses at the schloss.</p>", []string{"perrodon", "lafontaine", "madame"}},
			{"Baron Vordenburg", "<p>Descendant of the Moravian nobleman who hid Mircalla's grave; authority on vampire lore.</p>", []string{"vordenburg", "baron"}},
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
		MainChars: []struct {
			Name, LifeBefore, Conflict, Evolution, Psych string
			Keywords                                     []string
		}{
			{
				Name:       "Macbeth",
				LifeBefore: "<p>Celebrated Scottish general and Thane of Glamis, praised by King Duncan for valor against Norway and rebels.</p>",
				Conflict:   "<p>Torn between moral horror at regicide and intoxicating ambition fanned by prophecy.</p>",
				Evolution:  "<p>Hardens from hesitant conspirator into a blood-soaked, nihilistic tyrant ('a tale told by an idiot').</p>",
				Psych:      "<p>Fiercely imaginative, courageous in war, yet tormented by visions and desperate for certainty.</p>",
				Keywords:   []string{"macbeth"},
			},
			{
				Name:       "Lady Macbeth",
				LifeBefore: "<p>Macbeth's devoted, fiercely ambitious partner at Inverness Castle.</p>",
				Conflict:   "<p>Forces herself to suppress remorse in order to steel her husband, only for repressed guilt to fracture her mind.</p>",
				Evolution:  "<p>Transforms from iron-willed architect of Duncan's murder into a shattered sleepwalker crying 'Out, damned spot!'</p>",
				Psych:      "<p>Sharp, decisive, persuasive in crisis—yet ultimately crushed by isolation and conscience.</p>",
				Keywords:   []string{"lady macbeth"},
			},
			{
				Name:       "Banquo",
				LifeBefore: "<p>Macbeth's noble fellow general, promised by the witches to be the father of kings.</p>",
				Conflict:   "<p>Suspects Macbeth played 'most foully' for the crown while keeping his own honor intact.</p>",
				Evolution:  "<p>Murdered by Macbeth's assassins, yet returns as an accusing ghost at the royal feast.</p>",
				Psych:      "<p>Wise, cautious, skeptical of 'the instruments of darkness'.</p>",
				Keywords:   []string{"banquo"},
			},
			{
				Name:       "Macduff",
				LifeBefore: "<p>Loyal Thane of Fife who discovers Duncan's body and refuses to attend Macbeth's coronation.</p>",
				Conflict:   "<p>Flees to England for Scotland's sake, paying the devastating price of his family's murder.</p>",
				Evolution:  "<p>Channels grief into righteous resolve, slaying Macbeth and hailing Malcolm as rightful king.</p>",
				Psych:      "<p>Steadfast, candid, deeply feeling ('I must also feel it as a man').</p>",
				Keywords:   []string{"macduff"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"King Duncan", "<p>Gracious, trusting King of Scotland whose murder plunges the realm into darkness.</p>", []string{"duncan"}},
			{"Malcolm", "<p>Duncan's elder son and rightful heir, who tests Macduff's integrity in England and leads the liberation of Scotland.</p>", []string{"malcolm"}},
			{"The Three Witches", "<p>The Weird Sisters whose double-edged prophecies catalyze Macbeth's fall.</p>", []string{"witch", "weird"}},
			{"Lennox & Ross", "<p>Scottish thanes witnessing the kingdom's descent under Macbeth's tyranny.</p>", []string{"lennox", "ross"}},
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
		MainChars: []struct {
			Name, LifeBefore, Conflict, Evolution, Psych string
			Keywords                                     []string
		}{
			{
				Name:       "Jesus of Nazareth",
				LifeBefore: "<p>Born in Bethlehem of the line of David; raised in Nazareth after the flight into Egypt.</p>",
				Conflict:   "<p>Proclaims the Kingdom of Heaven while confronting hypocrisy, suffering, and the cross.</p>",
				Evolution:  "<p>From Galilean teacher and healer to crucified Messiah and risen Lord commissioning the disciples.</p>",
				Psych:      "<p>Compassionate toward the outcast, authoritative in teaching, resolute in obedience.</p>",
				Keywords:   []string{"jesus"},
			},
			{
				Name:       "Simon Peter",
				LifeBefore: "<p>Galilean fisherman called alongside his brother Andrew by the Sea of Galilee.</p>",
				Conflict:   "<p>Bold in confession yet tested by fear when walking on water and in the high priest's courtyard.</p>",
				Evolution:  "<p>Grows from impulsive fisherman into the foremost spokesman of the Twelve.</p>",
				Psych:      "<p>Passionate, outspoken, deeply devoted, learning humility through failure.</p>",
				Keywords:   []string{"peter", "simon"},
			},
			{
				Name:       "John the Baptist",
				LifeBefore: "<p>Prophetic voice in the Judean wilderness clad in camel's hair.</p>",
				Conflict:   "<p>Challenges Herod and religious leaders while preparing the way for the Messiah.</p>",
				Evolution:  "<p>Baptizes Jesus in the Jordan and bears faithful witness even from prison.</p>",
				Psych:      "<p>Austere, fearless, unwavering in calling for repentance.</p>",
				Keywords:   []string{"john"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Mary & Joseph", "<p>Parents of Jesus in the Nativity narrative and flight to Egypt.</p>", []string{"mary", "joseph"}},
			{"The Twelve Disciples", "<p>The inner circle called to learn, heal, and carry the message to all nations.</p>", []string{"disciples", "twelve", "judas", "thomas", "james"}},
			{"Pontius Pilate", "<p>Roman governor of Judea presiding over the trial of Jesus.</p>", []string{"pilate"}},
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
		MainChars: []struct {
			Name, LifeBefore, Conflict, Evolution, Psych string
			Keywords                                     []string
		}{
			{
				Name:       "Aeneas",
				LifeBefore: "<p>Trojan prince, son of Anchises and the goddess Venus, survivor of Troy's ten-year siege.</p>",
				Conflict:   "<p>Must repeatedly sacrifice personal happiness—especially his love for Dido—to fulfill a heavy civic and divine destiny.</p>",
				Evolution:  "<p>Matures from grieving exile into a resolute commander and founder-hero, tested to his moral limit in the final duel with Turnus.</p>",
				Psych:      "<p>Marked by <i>pietas</i>—reverence, endurance, and deep compassion weighed down by destiny.</p>",
				Keywords:   []string{"aeneas", "trojan chief", "pious prince"},
			},
			{
				Name:       "Queen Dido",
				LifeBefore: "<p>Tyrian princess who fled her murderous brother Pygmalion to found Carthage.</p>",
				Conflict:   "<p>Caught between her vow of fidelity to her slain husband Sychaeus and her consuming passion for Aeneas.</p>",
				Evolution:  "<p>Transforms from poised, magnanimous ruler into a heartbroken tragic queen cursing the future rivalry of Rome and Carthage.</p>",
				Psych:      "<p>Regal, generous, proud, and fiercely passionate.</p>",
				Keywords:   []string{"dido", "elissa", "queen"},
			},
			{
				Name:       "Turnus",
				LifeBefore: "<p>Bold prince of the Rutulians and favored suitor of Princess Lavinia before the Trojans' arrival.</p>",
				Conflict:   "<p>Defends his claimed bride and homeland against Trojan newcomers while whipped into frenzy by Juno and Alecto.</p>",
				Evolution:  "<p>Rises as a dazzling Achilles-like warrior on the battlefield before facing inevitable doom under Aeneas' blade.</p>",
				Psych:      "<p>Brave, impetuous, proud, and tragically outmatched by fate.</p>",
				Keywords:   []string{"turnus", "rutulian"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Anchises", "<p>Aeneas' revered father, carried from burning Troy and met again as a guiding shade in Elysium.</p>", []string{"anchises"}},
			{"Ascanius (Iulus)", "<p>Aeneas' young son and living emblem of the future Julian line of Rome.</p>", []string{"ascanius", "iulus"}},
			{"Venus & Juno", "<p>Opposing Olympian goddesses shaping the storms, passions, and battles of the epic.</p>", []string{"venus", "juno"}},
			{"Pallas & King Evander", "<p>Arcadian allies in Italy; Pallas' death at Turnus' hands seals the poem's climax.</p>", []string{"pallas", "evander"}},
		},
		DefaultPOV:     "3rdOmniscient",
		DefaultPOVChar: -1,
	}
	return installFromBlueprint(ctx, mgr, bp, chapters)
}

// installDraculaSample builds a chronologically dated 1897 epistolary showcase of Bram Stoker's Dracula
// tailored for demonstrating multi-POV structure, scene dates, and the Dracula/Alucard themes.
func installDraculaSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, "Dracula — 1897 Journal (Sample)", "Bram Stoker", "en-us")
	if err != nil {
		return nil, err
	}

	for _, w := range []string{"Transylvania", "Bistritz", "Carfax", "Whitby", "Nosferatu", "Harker", "Westenra", "Seward", "Holmwood", "Renfield", "szgany", "paprika"} {
		_ = projSvc.AddProjectDictionaryWord(ctx, w)
	}

	archSvc := service.NewArchitectureService(mgr)
	_, _ = archSvc.Save(ctx, "premise",
		`<p>When young English solicitor <b>Jonathan Harker</b> travels to Transylvania to finalize a London estate purchase for the enigmatic <b>Count Dracula</b>, he unleashes an ancient vampire upon Victorian England—forcing a small band of friends led by <b>Mina Harker</b> and <b>Professor Van Helsing</b> to race against the dark.</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "fabula",
		`<p><b>Act I — Transylvania (May–June 1897):</b> Jonathan Harker's journals chronicle his eerie journey via Bistritz and the Borgo Pass, his imprisonment inside Castle Dracula, and the Count's boxes of native earth shipped toward England.</p>`+
			`<p><b>Act II — Whitby &amp; London (August–September 1897):</b> The ghost ship <i>Demeter</i> runs aground at Whitby; Lucy Westenra falls under the Count's shadow; Dr. Seward observes Renfield's ominous ravings and summons Van Helsing.</p>`+
			`<p><b>Act III — The Hunt &amp; Borgo Pass (October–November 1897):</b> Mina compiles every diary, letter, and phonograph log into a unified timeline; the Crew of Light sterilizes Carfax Abbey and pursues Dracula's coffin back to Transylvania before sunset on November 6.</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "setting",
		`<p><b>May–November 1897:</b> From the forested Carpathian crags of <b>Castle Dracula</b> and the Golden Krone Hotel in <b>Bistritz</b>, across the North Sea to the cliffside abbey of <b>Whitby</b>, the crumbling chapel of <b>Carfax Abbey</b>, and the fog-lit streets and asylum of Victorian <b>London</b>.</p>`,
		model.StatusDone)

	strandSvc := service.NewStrandService(mgr)
	sJournal, _ := strandSvc.Create(ctx, "Jonathan Harker's Transylvania Captivity")
	_, _ = strandSvc.Update(ctx, sJournal.ID, sJournal.Name, `<p>The opening epistolary thread inside Castle Dracula, establishing the Count's powers, limitations, and London plot.</p>`, model.StatusDone)
	sShadow, _ := strandSvc.Create(ctx, "The Shadow Over Whitby & London")
	_, _ = strandSvc.Update(ctx, sShadow.ID, sShadow.Name, `<p>The arrival of the Demeter, Lucy's decline, Renfield's prophecy, and Dracula's infiltration of Victorian England.</p>`, model.StatusDone)
	sHunt, _ := strandSvc.Create(ctx, "The Crew of Light & Race to Borgo Pass")
	_, _ = strandSvc.Update(ctx, sHunt.ID, sHunt.Name, `<p>Mina's archival synthesis, Van Helsing's strategy, sanctifying the earth-boxes, and the final chase before sunset.</p>`, model.StatusDone)

	locSvc := service.NewLocationService(mgr)
	locBistritz, _ := locSvc.Create(ctx, "Golden Krone Hotel", "Romania", "Transylvania", "Bistritz")
	_, _ = locSvc.Update(ctx, locBistritz.ID, locBistritz.Location, locBistritz.Nation, locBistritz.State, locBistritz.City, `<p>Old-fashioned inn at the gateway to the Borgo Pass where the landlady urges Jonathan not to go and presses a crucifix around his neck.</p>`, model.StatusDone)
	locCastle, _ := locSvc.Create(ctx, "Castle Dracula", "Romania", "Transylvania", "Borgo Pass")
	_, _ = locSvc.Update(ctx, locCastle.ID, locCastle.Location, locCastle.Nation, locCastle.State, locCastle.City, `<p>Vast ruined fortress perched on a sheer Carpathian precipice—locked doors, no mirrors, and fifty earth-boxes waiting in the chapel vault.</p>`, model.StatusDone)
	locWhitby, _ := locSvc.Create(ctx, "Whitby Cliffs & St. Mary's Churchyard", "United Kingdom", "North Yorkshire", "Whitby")
	_, _ = locSvc.Update(ctx, locWhitby.ID, locWhitby.Location, locWhitby.Nation, locWhitby.State, locWhitby.City, `<p>Dramatic seaside harbor where the Russian schooner <i>Demeter</i> washes ashore during a midnight tempest.</p>`, model.StatusDone)
	locCarfax, _ := locSvc.Create(ctx, "Carfax Abbey & Seward's Asylum", "United Kingdom", "Essex", "Purfleet")
	_, _ = locSvc.Update(ctx, locCarfax.ID, locCarfax.Location, locCarfax.Nation, locCarfax.State, locCarfax.City, `<p>Ancient stone estate with a shadowy medieval chapel purchased by Count Dracula directly adjoining Dr. Seward's lunatic asylum.</p>`, model.StatusDone)
	locLondon, _ := locSvc.Create(ctx, "Piccadilly & London Docks", "United Kingdom", "Greater London", "London")
	_, _ = locSvc.Update(ctx, locLondon.ID, locLondon.Location, locLondon.Nation, locLondon.State, locLondon.City, `<p>Dracula's urban lairs and shipping routes out of the Thames toward the Black Sea.</p>`, model.StatusDone)

	charSvc := service.NewCharacterService(mgr)
	mcJonathan, _ := charSvc.CreateMain(ctx, "Jonathan Harker")
	_ = charSvc.SaveMainInterviewFreeText(ctx, mcJonathan.ID, "psychology", true, `<p>Methodical, brave young solicitor who keeps shorthand journals to cling to sanity while trapped in Castle Dracula.</p>`, model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcJonathan.ID, "conflict", `<p>Escapes the castle broken by terror, yet rises to defend Mina and lead the final pursuit across the Carpathians.</p>`, model.StatusDone)

	mcDracula, _ := charSvc.CreateMain(ctx, "Count Dracula")
	_ = charSvc.SaveMainInterviewFreeText(ctx, mcDracula.ID, "physionomy", true, `<p>Tall, aquiline, dressed wholly in black; pale, icy hands, sharp white teeth, and ears pointed at the tops.</p>`, model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcDracula.ID, "conflict", `<p>Centuries-old Székely warlord seeking new blood and dominion in the bustling heart of modern London.</p>`, model.StatusDone)

	mcMina, _ := charSvc.CreateMain(ctx, "Mina Harker (Murray)")
	_ = charSvc.SaveMainInterviewFreeText(ctx, mcMina.ID, "psychology", true, `<p>Sharp-minded, compassionate schoolmistress whose typewriter, shorthand, and train-timetable mastery become the team's greatest weapon.</p>`, model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcMina.ID, "evolutionduringthestory", `<p>Turns Dracula's telepathic link against him, guiding the hunters straight to his carriage before sunset.</p>`, model.StatusDone)

	mcVanHelsing, _ := charSvc.CreateMain(ctx, "Prof. Abraham Van Helsing")
	_ = charSvc.SaveMainInterviewFreeText(ctx, mcVanHelsing.ID, "psychology", true, `<p>Dutch physician, metaphysician, and polymath willing to accept evidence beyond rigid Victorian materialism.</p>`, model.StatusDone)

	scLucy, _ := charSvc.CreateSecondary(ctx, "Lucy Westenra")
	_, _ = charSvc.UpdateSecondary(ctx, scLucy.ID, scLucy.Name, `<p>Mina's radiant best friend in Whitby, courted by three suitors and targeted first by the Count.</p>`, model.StatusDone)
	scSeward, _ := charSvc.CreateSecondary(ctx, "Dr. John Seward")
	_, _ = charSvc.UpdateSecondary(ctx, scSeward.ID, scSeward.Name, `<p>Asylum director recording observations on wax phonograph cylinders; Van Helsing's former student.</p>`, model.StatusDone)
	scRenfield, _ := charSvc.CreateSecondary(ctx, "R. M. Renfield")
	_, _ = charSvc.UpdateSecondary(ctx, scRenfield.ID, scRenfield.Name, `<p>Zoophagous patient at Seward's asylum who senses the Master's approach ('The blood is the life!').</p>`, model.StatusDone)
	scArthurQuincey, _ := charSvc.CreateSecondary(ctx, "Arthur Holmwood & Quincey Morris")
	_, _ = charSvc.UpdateSecondary(ctx, scArthurQuincey.ID, scArthurQuincey.Name, `<p>Lord Godalming and the brave Texan adventurer who pledge their lives to destroy the Count.</p>`, model.StatusDone)

	refJon := model.CharacterRef{Kind: "main", ID: mcJonathan.ID}
	refDrac := model.CharacterRef{Kind: "main", ID: mcDracula.ID}
	refMina := model.CharacterRef{Kind: "main", ID: mcMina.ID}
	refVH := model.CharacterRef{Kind: "main", ID: mcVanHelsing.ID}
	refLucy := model.CharacterRef{Kind: "secondary", ID: scLucy.ID}
	refSew := model.CharacterRef{Kind: "secondary", ID: scSeward.ID}
	refRenf := model.CharacterRef{Kind: "secondary", ID: scRenfield.ID}
	refAQ := model.CharacterRef{Kind: "secondary", ID: scArthurQuincey.ID}

	type dracScene struct {
		title     string
		html      string
		locID     int64
		povType   string
		povCharID int64
		povKind   string
		chars     []model.CharacterRef
		strands   []int64
		sceneTime string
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
			reason: "<p>Reveal Dracula's supernatural nature step by step—no reflection, crawling down the sheer stone wall, and the fifty boxes of earth.</p>",
			scenes: []dracScene{
				{
					title: "5 May — Welcome to My House",
					html: `<p><i>5 May. The Castle.</i>—Within, stood a tall old man, clean shaven save for a long white moustache, and clad in black from head to foot, without a single speck of colour about him anywhere.</p>` +
						`<p>“Welcome to my house! Enter freely and of your own will!” He made no motion of stepping to meet me, but stood like a statue, as though his gesture of welcome had fixed him into stone. As I stepped across the threshold, his hand grasped mine with a strength which made me wince, an effect which was not lessened by the fact that it seemed as cold as ice—more like the hand of a dead than a living man.</p>` +
						`<p>Later, as the wolves howled outside the battlements, his eyes blazed red and he smiled: “Listen to them—the children of the night. What music they make!”</p>`,
					locID: locCastle.ID, povType: "1stOnMajor", povCharID: mcJonathan.ID, povKind: "main",
					chars: []model.CharacterRef{refJon, refDrac}, strands: []int64{sJournal.ID}, sceneTime: "1897-05-05T02:00",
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
			reason: "<p>Shift POV to Mina Murray in England as the Count's ship crashes into Whitby Harbor during a violent storm.</p>",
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
			title:  "Carfax Abbey & the Council of War",
			reason: "<p>Unite Van Helsing, Seward, Arthur, Quincey, Jonathan, and Mina as they piece together the diaries and plan the counterattack.</p>",
			scenes: []dracScene{
				{
					title: "20 September — Dr. Seward's Phonograph & Van Helsing's Diagnosis",
					html: `<p><i>20 September (Dr. Seward's Diary).</i>—Renfield grew frantic tonight, crying that “the Master is at hand.” Professor Van Helsing examined the records and laid bare a truth that defies our modern clinics: we are not fighting a mere malady, but the <i>Nosferatu</i>—the Un-Dead—who has taken root in the ancient chapel of Carfax directly next door.</p>`,
					locID: locCarfax.ID, povType: "1stOnMajor", povCharID: scSeward.ID, povKind: "secondary",
					chars: []model.CharacterRef{refSew, refVH, refRenf, refAQ}, strands: []int64{sShadow.ID, sHunt.ID}, sceneTime: "1897-09-20T21:00",
				},
				{
					title: "3 October — Sanctifying the Earth-Boxes",
					html: `<p><i>3 October (Mina Harker's Journal).</i>—I have typed out Jonathan’s shorthand journal, Dr. Seward’s wax cylinders, and all our letters in strict chronological order. Armed with our combined timeline, Jonathan, Arthur, Quincey, Dr. Seward, and Professor Van Helsing entered the dark vault of Carfax Abbey by lantern-light to lay the Sacred Wafer in every box of Transylvanian soil—forcing the Count out of London.</p>`,
					locID: locLondon.ID, povType: "1stOnMajor", povCharID: mcMina.ID, povKind: "main",
					chars: []model.CharacterRef{refMina, refJon, refVH, refSew, refAQ, refDrac}, strands: []int64{sHunt.ID}, sceneTime: "1897-10-03T19:00",
				},
			},
		},
		{
			title:  "Race to Borgo Pass",
			reason: "<p>Bring every character and narrative strand to a breathless climax against the setting sun in Transylvania.</p>",
			scenes: []dracScene{
				{
					title: "6 November — Before Sunset at Castle Dracula",
					html: `<p><i>6 November (Mina Harker's Journal).</i>—Snow sweeps down the Borgo Pass as the red disk of the sun sinks toward the Carpathian ridge. Below us, the Szgany gallop furiously toward the castle gates bearing the Count’s final earth-box.</p>` +
						`<p>Jonathan and Quincey spur their horses into the ring of gypsies, pry open the great pine lid, and—just as the last rim of sunlight touches the peaks—Jonathan’s Kukri knife flashes at the throat while Quincey’s bowie knife plunges into the heart. In a single breath, the whole body crumbles into dust, and a look of peace settles where only terror had reigned.</p>`,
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
		}
	}

	return meta, nil
}
