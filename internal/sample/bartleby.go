package sample

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

//go:embed bartleby_paragraphs.json
var bartlebyParagraphsJSON []byte

// InstallBartlebySample creates a complete, feature-rich Bibis-go sample project adapted from
// Herman Melville's public-domain novella "Bartleby, the Scrivener: A Story of Wall-Street" (1853).
// It showcases Architecture, Strands, Main & Secondary Characters (interviews + arcs), Locations,
// Chapters, Scenes, Revisions, Scene Tags (POV, Characters, Locations, Strands, Dates),
// Analysis charts, Regex Search, and the Project Dictionary.
func InstallBartlebySample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	var paragraphs []string
	if err := json.Unmarshal(bartlebyParagraphsJSON, &paragraphs); err != nil {
		return nil, fmt.Errorf("decode embedded Bartleby text: %w", err)
	}

	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, "Bartleby, the Scrivener (Sample)", "Herman Melville", "en-us")
	if err != nil {
		return nil, err
	}

	// Custom project dictionary (19th-century legal & Melville vocabulary)
	for _, w := range []string{"scrivener", "imprimis", "gingernuts", "Wall-Street", "conveyancer", "quadruplicates", "turnkey", "Cutlets", "Nippers"} {
		_ = projSvc.AddProjectDictionaryWord(ctx, w)
	}

	// 1. Architecture (Premise, Fabula, Setting)
	archSvc := service.NewArchitectureService(mgr)
	_, _ = archSvc.Save(ctx, "premise",
		`<p>An elderly, comfort-loving Wall Street lawyer hires a quiet copyist named <b>Bartleby</b>, whose polite, immovable refusal—<i>“I would prefer not to”</i>—gradually dismantles the office’s routines and forces the lawyer to confront the limits of commerce, charity, and human fellowship.</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "fabula",
		`<p><b>Act I — The Chambers:</b> The narrator introduces his placid legal practice on Wall Street and his eccentric copyists (Turkey, Nippers, and Ginger Nut), then hires the pallid, tireless Bartleby behind a green folding screen.</p>`+
			`<p><b>Act II — Escalating Refusal:</b> Asked to proofread a copy, Bartleby calmly answers <i>“I would prefer not to.”</i> Soon he refuses errands, collating, and eventually all copying, while the narrator discovers on a Sunday morning that Bartleby actually lives in the office.</p>`+
			`<p><b>Act III — Removal &amp; Reckoning:</b> Unable to evict Bartleby, the lawyer abandons his own chambers. The landlord has Bartleby committed to the Tombs, where the narrator visits him, finds him dead at the base of a stone wall, and later hears a haunting rumor that Bartleby once worked in Washington’s Dead Letter Office.</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "setting",
		`<p><b>New York City, circa 1853.</b> The story unfolds inside walled-in law chambers on <b>Wall Street</b>—hemmed in by white and black brick shafts—before widening briefly to <b>Trinity Church</b> on a quiet Sunday morning, the Egyptian-revival granite courtyard of <b>the Tombs (Halls of Justice)</b>, and the distant memory of the <b>Dead Letter Office</b> in Washington.</p>`,
		model.StatusDone)

	// 2. Narrative Strands
	strandSvc := service.NewStrandService(mgr)
	sResist, _ := strandSvc.Create(ctx, `Passive Resistance ("I would prefer not to")`)
	_, _ = strandSvc.Update(ctx, sResist.ID, sResist.Name,
		`<p>Tracks each stage of Bartleby’s quiet, non-violent refusal: from proofreading, to errands, to copying, to leaving the chambers, and finally to eating.</p>`,
		model.StatusDone)

	sConscience, _ := strandSvc.Create(ctx, "Wall Street Commerce vs. Conscience")
	_, _ = strandSvc.Update(ctx, sConscience.ID, sConscience.Name,
		`<p>The narrator’s ongoing inner struggle between his self-proclaimed prudence and business respectability versus genuine Christian charity toward an inconvenient fellow human.</p>`,
		model.StatusDone)

	sWalls, _ := strandSvc.Create(ctx, "Walls, Isolation & Dead Letters")
	_, _ = strandSvc.Update(ctx, sWalls.ID, sWalls.Name,
		`<p>Visual and thematic motif of enclosure: brick walls outside the windows, the green folding screen, the locked Sunday chambers, the granite walls of the Tombs, and undelivered dead letters.</p>`,
		model.StatusDone)

	// 3. Locations
	locSvc := service.NewLocationService(mgr)
	locChambers, _ := locSvc.Create(ctx, "Law Chambers, No. — Wall Street", "United States", "New York", "New York City")
	_, _ = locSvc.Update(ctx, locChambers.ID, locChambers.Location, locChambers.Nation, locChambers.State, locChambers.City,
		`<p>Upstairs legal chambers divided by ground-glass folding doors. One window looks onto a whitewashed air-shaft; the other faces a lofty black brick wall just ten feet away. Bartleby’s desk sits tucked behind a high green folding screen.</p>`,
		model.StatusDone)

	locTrinity, _ := locSvc.Create(ctx, "Trinity Church", "United States", "New York", "New York City")
	_, _ = locSvc.Update(ctx, locTrinity.ID, locTrinity.Location, locTrinity.Nation, locTrinity.State, locTrinity.City,
		`<p>Historic church at the head of Wall Street. The narrator’s Sunday walk toward Trinity Church triggers his fateful detour to the locked chambers.</p>`,
		model.StatusDone)

	locTombs, _ := locSvc.Create(ctx, "The Tombs (Halls of Justice)", "United States", "New York", "New York City")
	_, _ = locSvc.Update(ctx, locTombs.ID, locTombs.Location, locTombs.Nation, locTombs.State, locTombs.City,
		`<p>New York’s imposing municipal prison, built in severe Egyptian-revival masonry. Its enclosed grassy yard, surrounded by towering stone walls, becomes Bartleby’s final resting place.</p>`,
		model.StatusDone)

	locDeadLetter, _ := locSvc.Create(ctx, "Dead Letter Office", "United States", "District of Columbia", "Washington")
	_, _ = locSvc.Update(ctx, locDeadLetter.ID, locDeadLetter.Location, locDeadLetter.Nation, locDeadLetter.State, locDeadLetter.City,
		`<p>The postal bureau where undeliverable letters—containing rings, banknotes, pardons, and hopes—are sorted and burned each year. Rumored to be Bartleby’s former workplace.</p>`,
		model.StatusDone)

	// 4. Main Characters
	charSvc := service.NewCharacterService(mgr)

	// Main Character 1: The Narrator
	mcNarrator, _ := charSvc.CreateMain(ctx, "The Narrator (Wall Street Lawyer)")
	_ = charSvc.SaveMainInterviewAnswer(ctx, mcNarrator.ID, "personaldata", 0, `<p>Unnamed elderly attorney and former Master in Chancery in New York City.</p>`, model.StatusDone)
	_ = charSvc.SaveMainInterviewAnswer(ctx, mcNarrator.ID, "personaldata", 1, `<p>Around sixty years old; thirty years practicing law on Wall Street.</p>`, model.StatusDone)
	_ = charSvc.SaveMainInterviewFreeText(ctx, mcNarrator.ID, "psychology", true,
		`<p>Deeply values <b>prudence</b>, <b>method</b>, and an easy, undisturbed life. Proud of his connection to John Jacob Astor, yet genuinely tormented when commercial self-interest collides with pity for Bartleby.</p>`,
		model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcNarrator.ID, "lifebeforestorybeginning",
		`<p>Built a snug, lucrative conveyancing practice in New York, deliberately avoiding courtroom theatrics in favor of quiet bonds, mortgages, and title deeds.</p>`,
		model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcNarrator.ID, "conflict",
		`<p>Caught between his desire to protect his professional reputation and peace of mind, and an inescapable moral bond with a destitute clerk who refuses every practical offer of help.</p>`,
		model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcNarrator.ID, "evolutionduringthestory",
		`<p>Moves from amused tolerance, to exasperation, to guilty flight, and finally to a humbled, tragic empathy—closing the story with the lament: <i>“Ah Bartleby! Ah humanity!”</i></p>`,
		model.StatusDone)

	// Main Character 2: Bartleby
	mcBartleby, _ := charSvc.CreateMain(ctx, "Bartleby")
	_ = charSvc.SaveMainInterviewAnswer(ctx, mcBartleby.ID, "personaldata", 0, `<p>Bartleby (surname unknown). No known family, address, or personal papers.</p>`, model.StatusDone)
	_ = charSvc.SaveMainInterviewFreeText(ctx, mcBartleby.ID, "physionomy", true,
		`<p>Pallidly neat, pitiably respectable, incurably forlorn. Quiet voice, motionless posture, and pale gray eyes that spend hours gazing at the dead brick wall.</p>`,
		model.StatusDone)
	_ = charSvc.SaveMainInterviewFreeText(ctx, mcBartleby.ID, "behaviors", true,
		`<p>Initially copies day and night with silent, mechanical diligence. Subsists almost entirely on ginger-nuts; never drinks beer or tea; responds to every unwelcome demand with calm courtesy: <i>“I would prefer not to.”</i></p>`,
		model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcBartleby.ID, "lifebeforestorybeginning",
		`<p>A complete mystery during his life; only a posthumous rumor suggests he was once a subordinate clerk in the Dead Letter Office in Washington, dismissed upon a change in administration.</p>`,
		model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcBartleby.ID, "conflict",
		`<p>Total, passive withdrawal from the demands of utilitarian work and society, refusing to bend even when his own survival is at stake.</p>`,
		model.StatusDone)
	_, _ = charSvc.SaveMainNarrativeSection(ctx, mcBartleby.ID, "evolutionduringthestory",
		`<p>A stark descent into stillness: from tireless copyist, to motionless fixture in the chambers, to silent prisoner refusing food in the Tombs.</p>`,
		model.StatusDone)

	// 5. Secondary Characters
	scTurkey, _ := charSvc.CreateSecondary(ctx, "Turkey")
	_, _ = charSvc.UpdateSecondary(ctx, scTurkey.ID, scTurkey.Name,
		`<p>Short, pursy Englishman of about sixty. Brilliant, neat copyist in the morning, but flushed, blotted, and choleric after his noon dinner.</p>`,
		model.StatusDone)

	scNippers, _ := charSvc.CreateSecondary(ctx, "Nippers")
	_, _ = charSvc.UpdateSecondary(ctx, scNippers.ID, scNippers.Name,
		`<p>Whiskered, sallow young clerk of twenty-five plagued by ambition and indigestion. Irritable and constantly adjusting his desk height in the morning, calm and steady after lunch—the exact complement to Turkey.</p>`,
		model.StatusDone)

	scGinger, _ := charSvc.CreateSecondary(ctx, "Ginger Nut")
	_, _ = charSvc.UpdateSecondary(ctx, scGinger.ID, scGinger.Name,
		`<p>Twelve-year-old office boy and aspiring lawyer’s student whose main duty is fetching spicy ginger-nut cakes for Turkey, Nippers, and Bartleby.</p>`,
		model.StatusDone)

	scCutlets, _ := charSvc.CreateSecondary(ctx, "Mr. Cutlets (The Grub-Man)")
	_, _ = charSvc.UpdateSecondary(ctx, scCutlets.ID, scCutlets.Name,
		`<p>Broad, meat-faced purveyor of meals at the Tombs who assumes Bartleby is a gentleman forger and eagerly offers to serve him fine dinners.</p>`,
		model.StatusDone)

	// 6. Chapters & Scenes covering ALL 251 exact paragraphs of Melville's story
	chSvc := service.NewChapterService(mgr)
	sceneSvc := service.NewSceneService(mgr)

	joinRange := func(start, end int) string {
		if start < 0 {
			start = 0
		}
		if end > len(paragraphs) {
			end = len(paragraphs)
		}
		return strings.Join(paragraphs[start:end], "\n")
	}

	type sceneSpec struct {
		title        string
		start, end   int
		locID        int64
		chars        []model.CharacterRef
		strands      []int64
		sceneTime    string
		addDemoRev   bool
	}
	type chapterSpec struct {
		title  string
		reason string
		notes  string
		scenes []sceneSpec
	}

	refNarr := model.CharacterRef{Kind: "main", ID: mcNarrator.ID}
	refBart := model.CharacterRef{Kind: "main", ID: mcBartleby.ID}
	refTurk := model.CharacterRef{Kind: "secondary", ID: scTurkey.ID}
	refNipp := model.CharacterRef{Kind: "secondary", ID: scNippers.ID}
	refGing := model.CharacterRef{Kind: "secondary", ID: scGinger.ID}
	refCutl := model.CharacterRef{Kind: "secondary", ID: scCutlets.ID}

	plan := []chapterSpec{
		{
			title:  "Chambers on Wall Street",
			reason: "<p>Establish the narrator’s placid, self-satisfied worldview, his eccentric office staff, and the stark walled-in geography of the Wall Street chambers before Bartleby arrives.</p>",
			notes:  "<p>Notice how Turkey and Nippers form a comic half-day equilibrium—setting up the contrast with Bartleby’s eerie stillness.</p>",
			scenes: []sceneSpec{
				{
					title:     "The Law Office & Its Copyists",
					start:     0,
					end:       14,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refTurk, refNipp, refGing},
					strands:   []int64{sConscience.ID, sWalls.ID},
					sceneTime: "1853-09-01T09:00",
				},
				{
					title:     "Enter Bartleby",
					start:     14,
					end:       18,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refBart},
					strands:   []int64{sWalls.ID, sConscience.ID},
					sceneTime: "1853-09-05T09:30",
				},
			},
		},
		{
			title:  "I Would Prefer Not To",
			reason: "<p>Deliver the inciting refusal and escalate it in front of the entire office, testing the narrator’s authority and patience.</p>",
			notes:  "<p>Tip: Try opening <b>Project-Wide Find &amp; Replace</b> and searching with Regex <code>prefer not to\\b</code> to trace every occurrence of Bartleby’s refrain! Scene 1 also includes a cloned Revision 2 to demo Revisions.</p>",
			scenes: []sceneSpec{
				{
					title:      "The First Refusal",
					start:      18,
					end:        50,
					locID:      locChambers.ID,
					chars:      []model.CharacterRef{refNarr, refBart, refTurk, refNipp, refGing},
					strands:    []int64{sResist.ID, sConscience.ID},
					sceneTime:  "1853-09-08T14:00",
					addDemoRev: true,
				},
				{
					title:     "Four-in-Hand & Ginger-Nuts",
					start:     50,
					end:       83,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refBart, refTurk, refNipp, refGing},
					strands:   []int64{sResist.ID, sConscience.ID},
					sceneTime: "1853-09-14T11:00",
				},
			},
		},
		{
			title:  "Sunday Morning on Wall Street",
			reason: "<p>Shatter the narrator’s comfortable distance by revealing Bartleby’s utter homelessness and solitude.</p>",
			notes:  "<p>The Sunday stillness of Wall Street transforms Bartleby from a workplace nuisance into a figure of profound, unsettling pathos.</p>",
			scenes: []sceneSpec{
				{
					title:     "A Reconciled Routine",
					start:     83,
					end:       85,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refBart},
					strands:   []int64{sConscience.ID},
					sceneTime: "1853-09-20T16:00",
				},
				{
					title:     "Locked Out on a Sunday",
					start:     85,
					end:       125,
					locID:     locTrinity.ID,
					chars:     []model.CharacterRef{refNarr, refBart, refTurk, refNipp},
					strands:   []int64{sWalls.ID, sConscience.ID, sResist.ID},
					sceneTime: "1853-09-25T10:30",
				},
			},
		},
		{
			title:  "Dead-Wall Reveries",
			reason: "<p>Bring the office standoff to a crisis as Bartleby gives up copying altogether and resists eviction.</p>",
			notes:  "<p>Notice how even Turkey and Nippers unconsciously begin borrowing the word <i>“prefer”</i>.</p>",
			scenes: []sceneSpec{
				{
					title:     "No More Copying",
					start:     125,
					end:       146,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refBart},
					strands:   []int64{sResist.ID, sWalls.ID},
					sceneTime: "1853-10-03T10:00",
				},
				{
					title:     "Six Days' Notice",
					start:     146,
					end:       171,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refBart, refTurk, refNipp},
					strands:   []int64{sResist.ID, sConscience.ID},
					sceneTime: "1853-10-10T09:15",
				},
			},
		},
		{
			title:  "Moving Chambers",
			reason: "<p>Show the narrator’s drastic escape—relocating his entire law office—and the inevitable social backlash when the landlord confronts Bartleby.</p>",
			notes:  "<p>The narrator’s final cascade of job offers (clerkship, bartending, travel companion, even his own home) shows both his awakened guilt and Bartleby’s absolute immobility.</p>",
			scenes: []sceneSpec{
				{
					title:     "Abandoning the Office",
					start:     171,
					end:       185,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refBart, refTurk, refNipp, refGing},
					strands:   []int64{sConscience.ID, sWalls.ID},
					sceneTime: "1853-10-18T15:00",
				},
				{
					title:     "Haunting the Banisters",
					start:     185,
					end:       214,
					locID:     locChambers.ID,
					chars:     []model.CharacterRef{refNarr, refBart},
					strands:   []int64{sResist.ID, sConscience.ID},
					sceneTime: "1853-10-25T13:00",
				},
			},
		},
		{
			title:  "The Tombs & the Dead Letter Office",
			reason: "<p>Bring Bartleby’s silent tragedy to its close inside the prison walls and supply the haunting epilogue of the Dead Letter Office.</p>",
			notes:  "<p>The final two paragraphs tie every motif—walls, silence, missed connection, and human sorrow—into Melville’s closing cry.</p>",
			scenes: []sceneSpec{
				{
					title:     "The Halls of Justice",
					start:     214,
					end:       240,
					locID:     locTombs.ID,
					chars:     []model.CharacterRef{refNarr, refBart, refCutl},
					strands:   []int64{sWalls.ID, sConscience.ID, sResist.ID},
					sceneTime: "1853-11-01T14:30",
				},
				{
					title:     "With Kings and Counselors",
					start:     240,
					end:       249,
					locID:     locTombs.ID,
					chars:     []model.CharacterRef{refNarr, refBart, refCutl},
					strands:   []int64{sWalls.ID, sConscience.ID},
					sceneTime: "1853-11-05T11:00",
				},
				{
					title:     "Epilogue: Dead Letters",
					start:     249,
					end:       251,
					locID:     locDeadLetter.ID,
					chars:     []model.CharacterRef{refNarr, refBart},
					strands:   []int64{sWalls.ID, sConscience.ID},
					sceneTime: "1853-12-01T18:00",
				},
			},
		},
	}

	povCharID := mcNarrator.ID
	for _, chSpec := range plan {
		ch, err := chSvc.Create(ctx, chSpec.title)
		if err != nil {
			return nil, err
		}
		_, _ = chSvc.SaveReason(ctx, ch.ID, chSpec.reason, model.StatusDone)
		_, _ = chSvc.SaveNotes(ctx, ch.ID, chSpec.notes)

		for _, scSpec := range chSpec.scenes {
			sc, err := sceneSvc.Create(ctx, ch.ID, scSpec.title)
			if err != nil {
				return nil, err
			}
			bodyHTML := joinRange(scSpec.start, scSpec.end)
			if _, err := sceneSvc.SaveActiveContent(ctx, sc.ID, bodyHTML, model.StatusDone); err != nil {
				return nil, err
			}
			locID := scSpec.locID
			if _, err := sceneSvc.UpdateActiveTags(ctx, sc.ID, service.SceneTagsInput{
				LocationID:       &locID,
				POVType:          "1stOnMinor",
				POVCharacterKind: "main",
				POVCharacterID:   &povCharID,
				SceneTime:        scSpec.sceneTime,
				TimeGregorian:    true,
				CharacterRefs:    scSpec.chars,
				StrandIDs:        scSpec.strands,
			}); err != nil {
				return nil, err
			}
			if scSpec.addDemoRev {
				_, _ = sceneSvc.CreateRevision(ctx, sc.ID)
			}
		}
	}

	return meta, nil
}
