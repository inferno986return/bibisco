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

	// 3. Locations (with fine-grained attributes, real Wall Street coordinates, US 555 office phone, and nested Sub-location!)
	locSvc := service.NewLocationService(mgr)
	locChambers, _ := locSvc.CreateWithParent(ctx, nil, "Law Chambers, No. — Wall Street", "United States", "New York", "New York City", "Legal Conveyancing Office", "interior")
	_, _ = locSvc.UpdateDetails(ctx, locChambers.ID, service.LocationUpdateInput{
		Location:        locChambers.Location,
		Nation:          locChambers.Nation,
		State:           locChambers.State,
		City:            locChambers.City,
		Address:         "Wall Street (Second Floor)",
		PostalCode:      "10005",
		Phone:           "555-0153",
		Coordinates:     "40.7074, -74.0113",
		BuildingPurpose: "Legal Conveyancing Office",
		SettingType:     "interior",
		HTML:            `<p>Upstairs legal chambers divided by ground-glass folding doors. One window looks onto a whitewashed air-shaft; the other faces a lofty black brick wall just ten feet away. Bartleby’s desk sits tucked behind a high green folding screen.</p>`,
		Status:          model.StatusDone,
	})
	// Sub-location nested inside the Law Chambers
	locScreen, _ := locSvc.CreateWithParent(ctx, &locChambers.ID, "Bartleby’s Corner (Behind the Green Folding Screen)", "", "", "", "Copyist’s Alcove & Secret Hermitage", "interior")
	_, _ = locSvc.UpdateDetails(ctx, locScreen.ID, service.LocationUpdateInput{
		ParentID:        &locChambers.ID,
		Location:        locScreen.Location,
		Nation:          locScreen.Nation,
		State:           locScreen.State,
		City:            locScreen.City,
		BuildingPurpose: "Copyist’s Alcove & Secret Hermitage",
		SettingType:     "interior",
		HTML:            `<p>A cramped corner by a dim side window three feet from a dead black brick wall—isolating Bartleby from sight while keeping him within earshot of the lawyer’s voice.</p>`,
		Status:          model.StatusDone,
	})

	locTrinity, _ := locSvc.CreateWithParent(ctx, nil, "Trinity Church", "United States", "New York", "New York City", "Episcopal Parish Church", "both")
	_, _ = locSvc.UpdateDetails(ctx, locTrinity.ID, service.LocationUpdateInput{
		Location:        locTrinity.Location,
		Nation:          locTrinity.Nation,
		State:           locTrinity.State,
		City:            locTrinity.City,
		Address:         "89 Broadway",
		PostalCode:      "10006",
		Coordinates:     "40.7081, -74.0121",
		BuildingPurpose: "Episcopal Parish Church",
		SettingType:     "both",
		HTML:            `<p>Historic church at the head of Wall Street. The narrator’s Sunday walk toward Trinity Church triggers his fateful detour to the locked chambers.</p>`,
		Status:          model.StatusDone,
	})

	locTombs, _ := locSvc.CreateWithParent(ctx, nil, "The Tombs (Halls of Justice)", "United States", "New York", "New York City", "Municipal Prison", "both")
	_, _ = locSvc.UpdateDetails(ctx, locTombs.ID, service.LocationUpdateInput{
		Location:        locTombs.Location,
		Nation:          locTombs.Nation,
		State:           locTombs.State,
		City:            locTombs.City,
		Address:         "Centre Street & Leonard Street",
		PostalCode:      "10013",
		Coordinates:     "40.7163, -74.0017",
		BuildingPurpose: "Municipal Prison",
		SettingType:     "both",
		HTML:            `<p>New York’s imposing municipal prison, built in severe Egyptian-revival masonry. Its enclosed grassy yard, surrounded by towering stone walls, becomes Bartleby’s final resting place.</p>`,
		Status:          model.StatusDone,
	})

	locDeadLetter, _ := locSvc.CreateWithParent(ctx, nil, "Dead Letter Office", "United States", "District of Columbia", "Washington", "Federal Postal Sorting Bureau", "interior")
	_, _ = locSvc.UpdateDetails(ctx, locDeadLetter.ID, service.LocationUpdateInput{
		Location:        locDeadLetter.Location,
		Nation:          locDeadLetter.Nation,
		State:           locDeadLetter.State,
		City:            locDeadLetter.City,
		Coordinates:     "38.8951, -77.0226",
		BuildingPurpose: "Federal Postal Sorting Bureau",
		SettingType:     "interior",
		HTML:            `<p>The postal bureau where undeliverable letters—containing rings, banknotes, pardons, and hopes—are sorted and burned each year. Rumored to be Bartleby’s former workplace.</p>`,
		Status:          model.StatusDone,
	})

	// 3b. Food & Drink (iconic meals revealing character in Wall Street chambers)
	populateSampleFoods(ctx, mgr, []sampleFoodSpec{
		{
			Name:              "Ginger-Nuts",
			Category:          "Pastry & Dessert",
			Origin:            "Mid-19th-Century New York Bakeries",
			SensoryNotes:      "Small, round, crisp, warmly spiced with fiery ground ginger and dark molasses",
			StorySignificance: "Bartleby’s sole daily sustenance—ironically fiery and spicy, yet producing not the slightest heat or temper in his pale, tranquil nature.",
			RecipeNotes:       "250g flour, 100g butter, 100g brown sugar, 4 tbsp dark molasses/treacle, 2 tsp ground ginger, 1/2 tsp baking soda, pinch of salt. Bake at 180°C (350°F) for 10–12 min until crisp.",
			HTML:              "<p>The office errand boy is literally nicknamed <b>Ginger Nut</b> for fetching bags of these spiced penny-cakes for the clerks—and especially for Bartleby, who never leaves the chambers for dinner.</p>",
		},
		{
			Name:              "Turkey’s Noon Roast & Ale",
			Category:          "Main Dish",
			Origin:            "Lower Manhattan Chophouses",
			SensoryNotes:      "Hearty midday mutton or beef roast washed down with heavy brown ale",
			StorySignificance: "Splits Turkey’s personality neatly in two at 12:00 sharp: calm, immaculate scrivener before noon; flushed, blotted, and combustible afterward.",
			HTML:              "<p>Melville uses midday dining habits as comic clockwork—Turkey’s glowing afternoon face and Nippers’ morning indigestion balance each other out across the workday.</p>",
		},
	})

	// 4. Main Characters (Complete Character Sheets: all 6 interview sections + all 3 arc sections)
	charSvc := service.NewCharacterService(mgr)

	mcNarrator, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "The Narrator (Wall Street Lawyer)",
		PersonalQA: map[int]string{
			0:  "<p>Unnamed (referred to only as a Master in Chancery and Wall Street attorney).</p>",
			1:  "<p>Withheld throughout the novella to underscore his role as a representative man of Wall Street.</p>",
			2:  "<p>None; his clerks address him strictly as 'Sir'.</p>",
			3:  "<p>Male.</p>",
			4:  "<p>Approximately sixty years old, with thirty years in legal practice.</p>",
			5:  "<p>New York State (implied lifelong New Yorker).</p>",
			6:  "<p>New York City, commuting daily to his upstairs chambers on Wall Street.</p>",
			7:  "<p>Classical legal training and bar admission in New York equity and conveyancing law.</p>",
			8:  "<p>Elderly conveyancer and former Master in Chancery—handling bonds, mortgages, and title deeds.</p>",
			9:  "<p>Comfortably wealthy; prides himself on lucrative clients such as John Jacob Astor.</p>",
			10: "<p>A respectable private townhouse in mid-19th-century New York.</p>",
			11: "<p>Owns his home and leases prime legal chambers on Wall Street.</p>",
			12: "<p>Generally robust and placid, though his nerves are badly frayed by Bartleby's passive defiance.</p>",
		},
		Physionomy: `<p>An elderly, dignified gentleman of sixty—tidy, well-fed, and conservatively groomed. Keeps a neat coat, spectacles for legal manuscripts, and an unhurried, sedentary bearing suited to quiet desk work rather than noisy courtrooms.</p>`,
		Behaviors:  `<p>Speaks in measured, polished, lawyerly periods laced with wry self-deprecation. Dislikes scenes, raised voices, and disruption; prefers gentle persuasion, small compromises, and carefully timed generosity (such as gifting Turkey a respectable coat).</p>`,
		Sociology:  `<p>A lifelong bachelor whose closest daily society consists of his three eccentric clerks—Turkey, Nippers, and Ginger Nut—alongside wealthy Wall Street landlords, fellow attorneys, and the memory of John Jacob Astor's patronage.</p>`,
		Psychology: `<p>Deeply values <b>prudence</b>, <b>method</b>, and an easy, undisturbed life. Self-aware enough to recognise his own cowardice when convenience clashes with Christian charity, yet genuinely haunted by a fraternal pity he can neither explain nor shake.</p>`,
		Ideas:      `<p>Conventional Episcopalian churchgoer (attends Trinity Church on Sundays) who reads Jonathan Edwards on the Will and Joseph Priestley on Necessity to rationalise Bartleby's presence. Fascinated by quiet order, steady investments, and avoiding public scandal.</p>`,
		LifeBefore: `<p>Built a snug, lucrative conveyancing practice in New York, deliberately avoiding courtroom theatrics in favor of quiet bonds, mortgages, and title deeds. His appointment as Master in Chancery brought sudden extra copying work—prompting him to hire Bartleby.</p>`,
		Conflict:   `<p>Caught between his desire to protect his professional reputation and peace of mind, and an inescapable moral bond with a destitute clerk who politely refuses every practical offer of help.</p>`,
		Evolution:  `<p>Moves from amused tolerance, to exasperation, to guilty flight when he moves offices, and finally to a humbled, tragic empathy at the Tombs—closing the story with the lament: <i>“Ah Bartleby! Ah humanity!”</i></p>`,
		Ocean: &model.OceanProfile{
			Openness:              44,
			Conscientiousness:     82,
			Extraversion:          56,
			Agreeableness:         74,
			Neuroticism:           58,
			OpennessNote:          "Prefers safe routines and quiet conveyancing over courtroom drama.",
			ConscientiousnessNote: "Prides himself on prudence, method, and respectable order.",
			ExtraversionNote:      "Genial host and conversationalist who still prizes quiet comfort.",
			AgreeablenessNote:     "Genuinely compassionate toward Bartleby, yet shrinks from social scandal.",
			NeuroticismNote:       "Steadily rattled by Bartleby’s polite defiance and lingering guilt.",
		},
	})

	mcBartleby, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "Bartleby",
		PersonalQA: map[int]string{
			0:  "<p>Bartleby.</p>",
			1:  "<p>Unknown—never discloses a surname or family lineage.</p>",
			2:  "<p>None, though his employer privately calls him 'the scrivener' and 'a fixture in my chamber'.</p>",
			3:  "<p>Male.</p>",
			4:  "<p>Uncertain—appears to be a pale young-to-middle-aged man, ageless in his exhaustion.</p>",
			5:  "<p>Unknown; only a posthumous rumor connects him to Washington, D.C.</p>",
			6:  "<p>Secretly lives inside the Wall Street law chambers, sleeping on a couch behind his folding screen, until committed to the Tombs.</p>",
			7:  "<p>Literate, fastidious penman capable of rapid, flawless legal copying.</p>",
			8:  "<p>Law-copyist (scrivener); allegedly a former subordinate clerk in the Dead Letter Office.</p>",
			9:  "<p>Completely destitute—keeps a few coins knotted in an old bandana handkerchief inside his desk.</p>",
			10: "<p>No home of his own; treats the corner behind the green screen as his sole hermitage.</p>",
			11: "<p>Neither owns nor rents—occupies his desk silently until evicted by the landlord and police.</p>",
			12: "<p>Frail, chronically undernourished, and possibly suffering eye strain from dim window light; ultimately wastes away refusing food.</p>",
		},
		Physionomy: `<p>Pallidly neat, pitiably respectable, incurably forlorn. Slight build, motionless posture, austere clean-shaven face, and pale gray eyes that spend long silent hours gazing at the dead black brick wall three feet beyond his window.</p>`,
		Behaviors:  `<p>Initially copies day and night by sunlight and candlelight with silent, mechanical diligence. Subsists almost entirely on spicy ginger-nut cakes; never drinks beer, tea, or coffee; speaks in a remarkably mild, firm, flute-like tone, answering every unwelcome demand with calm courtesy: <i>“I would prefer not to.”</i></p>`,
		Sociology:  `<p>Utterly isolated—receives no letters, has no visitors, never goes out to dinner or on Sunday walks, and declines every attempt at personal conversation. His only sustained human connection is the baffled, reluctant bond with the narrator.</p>`,
		Psychology: `<p>Inscrutable, tranquil, and immovable. Displays neither anger nor malice—only a quiet, absolute refusal to participate in the utilitarian machinery of commerce or to explain himself to the world.</p>`,
		Ideas:      `<p>Never states any creed, political belief, or ambition. Rejects both charity and coercion equally; his entire philosophy is distilled into passive non-compliance and silent contemplation of walls.</p>`,
		LifeBefore: `<p>A complete mystery during his life; only a posthumous rumor suggests he was once a subordinate clerk in the Dead Letter Office in Washington, sorting rings, banknotes, pardons, and letters addressed to the dead, before being dismissed upon a change in administration.</p>`,
		Conflict:   `<p>Total, passive withdrawal from the demands of utilitarian work and society, refusing to bend or relocate even when his own survival is at stake.</p>`,
		Evolution:  `<p>A stark, methodical descent into stillness: from tireless copyist, to refusing proofreading, to giving up copying altogether, to haunting the banisters after the lawyer flees, and finally to silent prisoner refusing food at the base of the granite prison wall.</p>`,
		Ocean: &model.OceanProfile{
			Openness:              35,
			Conscientiousness:     68,
			Extraversion:          4,
			Agreeableness:         40,
			Neuroticism:           22,
			OpennessNote:          "Utterly detached from novelty, travel, or conventional ambition.",
			ConscientiousnessNote: "Initially writes with tireless precision before ceasing all labour.",
			ExtraversionNote:      "Extreme solitude—never dines out, never chats, lives behind a screen.",
			AgreeablenessNote:     "Never hostile or rude, yet immovable in his refusal to cooperate.",
			NeuroticismNote:       "Eerily calm and unruffled—never raises his voice or panics.",
		},
	})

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
