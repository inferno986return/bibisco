package sample

import (
	"context"
	"time"

	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

// installMagiSample builds Sample #9: O. Henry's classic short story "The Gift of the Magi" (1905),
// showcasing compact 3-part short-story pacing, situational irony / moral fable craft, OCEAN profiles,
// fine-grained NYC Locations + Sub-locations, and Food & Drink (Christmas Eve pork chops & coffee).
func installMagiSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	chapters, err := loadGzippedChapters("magi.json.gz")
	if err != nil {
		return nil, err
	}
	bp := sampleBlueprint{
		ProjectTitle: "The Gift of the Magi (Sample)",
		Author:       "O. Henry (William Sydney Porter)",
		Language:     "en-us",
		Dictionary:   []string{"Dillingham", "Sofronie", "pier-glass", "fob", "meretricious", "Coney", "Magi", "parsimony", "chronometer"},
		Premise:      `<p>On Christmas Eve with only <b>$1.87</b> in her purse, devoted young wife <b>Della</b> sells her prized cascade of hair to buy a platinum fob chain for her husband <b>Jim’s</b> heirloom gold watch—unaware that Jim has just sold his watch to buy the jewelled tortoise-shell combs she longed for.</p>`,
		Fabula:       `<p><b>Movement I:</b> Counting $1.87 in their shabby $8-a-week flat, Della resolves to sacrifice her knee-length brown hair. <b>Movement II:</b> Madame Sofronie pays $20 for the hair; Della finds a dignified platinum fob chain for $21, curls her cropped hair, and sets the coffee and pork chops ready for seven o’clock. <b>Movement III:</b> Jim arrives frozen in astonishment—revealing the mutual double sacrifice that proves these “two foolish children” are the wisest givers of all: the Magi.</p>`,
		Setting:      `<p><b>New York City, Christmas Eve, 1905.</b> An $8-a-week furnished flat with a broken electric doorbell, a narrow pier-glass mirror, Madame Sofronie’s second-floor hair shop, and snowy Broadway shop windows glowing on December 24th.</p>`,
		Strands: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Sacrifice & Mutual Love", "<p>Della and Jim each silently surrender their single greatest material treasure for the other’s joy.</p>", []string{"love", "jim", "della", "christmas", "present", "gift", "magi"}},
			{"Poverty & Quiet Pride", "<p>The $8 flat, $20 weekly salary, haggled pennies, old brown coat, and faded Dillingham nameplate.</p>", []string{"dollar", "cents", "flat", "twenty", "shabby", "coat", "gloves"}},
			{"Situational Irony (The Two Treasures)", "<p>The twin motifs of Della’s cascading hair and Jim’s ancestral gold watch converging in O. Henry’s unforgettable twist.</p>", []string{"hair", "watch", "chain", "combs", "sofronie", "mirror", "pier-glass"}},
		},
		Locations: []struct {
			Name, Nation, State, City, Desc string
			Keywords                        []string
		}{
			{"The $8-a-Week Furnished Flat", "United States", "New York", "New York City", "<p>Della and Jim’s modest tenement apartment with a shabby couch, a letter-box too small for letters, an uncoaxable electric button, and a warm stove waiting for Christmas Eve supper.</p>", []string{"flat", "couch", "door", "stove", "chops", "coffee", "mirror"}},
			{"Mme. Sofronie’s Hair Goods Shop", "United States", "New York", "New York City", "<p>Second-floor shop specialising in hair goods of all kinds, run by the brisk, chilly Madame Sofronie who buys Della’s cascade for twenty dollars.</p>", []string{"sofronie", "hair goods", "flight", "twenty dollars"}},
			{"Broadway Shopfront & Jeweller’s", "United States", "New York", "New York City", "<p>Bustling Christmas Eve storefronts along Broadway where Della discovers the simple, chaste platinum fob chain—and where Jim once admired the pure tortoise-shell combs.</p>", []string{"broadway", "stores", "chain", "window", "combs", "shop"}},
		},
		LocationMeta: map[int]sampleLocMeta{
			0: {Address: "55 Irving Place (near Gramercy Park)", PostalCode: "10003", Phone: "555-0105", Coordinates: "40.7359, -73.9872", Purpose: "Tenement Furnished Flat", SettingType: "interior"},
			1: {Address: "14th Street & Union Square", PostalCode: "10003", Phone: "555-0120", Coordinates: "40.7359, -73.9911", Purpose: "Second-Floor Hair Merchant", SettingType: "interior"},
			2: {Address: "Broadway Shopping District", PostalCode: "10012", Coordinates: "40.7233, -73.9985", Purpose: "Jeweller & Fancy Goods Shop", SettingType: "both"},
		},
		SubLocations: []sampleSubLoc{
			{ParentIdx: 0, Name: "Pier-Glass Mirror Between the Windows", Purpose: "Narrow Wall Mirror", SettingType: "interior", Desc: "<p>A slender vertical mirror where Della lets down her rippling chestnut hair before making her fateful decision—and where she later inspects her tiny truant-schoolboy curls.</p>"},
			{ParentIdx: 0, Name: "Small Kitchen Stove & Table", Purpose: "Evening Hearth", SettingType: "interior", Desc: "<p>Where the coffee pot simmers and the frying-pan stands ready for Jim’s Christmas Eve pork chops at seven o’clock sharp.</p>"},
		},
		Foods: []sampleFoodSpec{
			{
				Name:              "Jim’s Christmas Eve Pork Chops",
				Category:          "Main Dish",
				Origin:            "New York Working-Class Kitchen (1905)",
				SensoryNotes:      "Sizzling pan-seared pork chops browning on the back of a cast-iron stove while winter snow falls outside",
				StorySignificance: "After the stunned silence of the double sacrifice, Jim’s tender command—'Let’s put our Christmas presents away and keep ’em a while... I’ll put the chops on'—grounds the moral fable in warm, ordinary human love.",
				HTML:              "<p>O. Henry ends the emotional climax not on abstract sermonising, but on a hot frying pan ready for dinner—proving that love lives in everyday domestic care.</p>",
			},
			{
				Name:              "Della’s Seven-O’Clock Coffee",
				Category:          "Drink & Beverage",
				Origin:            "The $8 Furnished Flat",
				SensoryNotes:      "Hot, dark brewed coffee kept ready on the stove for Jim’s exact return from work",
				StorySignificance: "Signals Della’s quiet devotion and anxious anticipation as she sits near the door holding the platinum fob chain and praying Jim still finds her pretty.",
				HTML:              "<p><i>“At 7 o’clock the coffee was made and the frying-pan was on the back of the stove hot and ready to cook the chops.”</i></p>",
			},
		},
		MainChars: []mainCharSheet{
			{
				Name: "Della Dillingham Young",
				PersonalQA: map[int]string{
					0: "<p>Della.</p>", 1: "<p>Dillingham Young (married name).</p>",
					2: "<p>Dell (fondly by Jim).</p>", 3: "<p>Female.</p>",
					4: "<p>Early twenties (young newlywed).</p>", 5: "<p>United States (New York).</p>",
					6: "<p>An $8-a-week furnished flat in New York City.</p>",
					7: "<p>Practical domestic schooling and sharp household budgeting.</p>",
					8: "<p>Homemaker managing a tight $20-a-week household budget.</p>",
					9: "<p>Working poor—haggles pennies with the grocer, vegetable man, and butcher to save $1.87 for Christmas.</p>",
					10: "<p>A modest furnished flat with a shabby couch and a narrow pier-glass.</p>",
					11: "<p>Rents for $8 per week.</p>",
					12: "<p>Youthful, energetic, and glowing with affection.</p>",
				},
				Physionomy: "<p>Slender, nimble young woman whose crowning glory is a rippling brown cascade of hair reaching below her knee—transformed in an afternoon into close-lying curls that make her look wonderfully like a truant schoolboy.</p>",
				Behaviors:  "<p>Impulsive in generosity, fiercely thrifty for herself yet lavish in love for Jim; moves in quick bursts of tears, resolve, and bright laughter.</p>",
				Sociology:  "<p>Her entire emotional universe revolves around Jim—waiting daily for his 7 p.m. footstep on the stair and hugging him fiercely whenever he enters.</p>",
				Psychology: "<p>Warm, expressive, self-sacrificing, and anxious to please; momentarily terrified Jim will stop loving her without her hair, yet brave enough to give it up anyway.</p>",
				Ideas:      "<p>Believes love is measured not by wealth or practicality, but by giving the finest, rarest thing you have to the person you love.</p>",
				LifeBefore: "<p>Married Jim during slightly more prosperous days when he earned $30 a week; cheerfully adapted to leaner times on $20 a week.</p>",
				Conflict:   "<p>Possesses only $1.87 on Christmas Eve yet refuses to give Jim anything less than a gift worthy of his quiet dignity.</p>",
				Evolution:  "<p>Moves from tearful helplessness over $1.87, through daring self-sacrifice, to discovering that Jim’s love never depended on her hair at all.</p>",
				Ocean: &model.OceanProfile{
					Openness:              70,
					Conscientiousness:     76,
					Extraversion:          66,
					Agreeableness:         94,
					Neuroticism:           64,
					AgreeablenessNote:     "Overflowing warmth and unhesitating self-sacrifice for Jim.",
					NeuroticismNote:       "Quick to sob on the shabby couch and fret about Jim’s reaction, yet rallies with fierce love.",
				},
				Keywords: []string{"della", "dell"},
			},
			{
				Name: "Jim (James Dillingham Young)",
				PersonalQA: map[int]string{
					0: "<p>James (Jim).</p>", 1: "<p>Dillingham Young.</p>",
					2: "<p>Jim.</p>", 3: "<p>Male.</p>",
					4: "<p>Twenty-two years old.</p>", 5: "<p>United States (New York).</p>",
					6: "<p>The $8-a-week furnished flat in New York City.</p>",
					7: "<p>Working commercial clerkship.</p>",
					8: "<p>Salaried clerk earning $20 a week (down from $30).</p>",
					9: "<p>Strained working class—needs a new overcoat and has no gloves in December.</p>",
					10: "<p>Rented $8-a-week New York flat.</p>",
					11: "<p>Tenant.</p>",
					12: "<p>Thin, serious, tired from long hours yet steady and tender.</p>",
				},
				Physionomy: "<p>Thin, very serious twenty-two-year-old burdened early with supporting a household; wears a worn overcoat and bare hands in the December chill, yet radiates quiet grace.</p>",
				Behaviors:  "<p>Never late home at seven o’clock; pauses in stunned, immovable silence when surprised, then breaks into a wry, tender smile and embraces Della with complete composure.</p>",
				Sociology:  "<p>Deeply devoted husband who quietly remembers the exact Broadway window combs Della worshipped from afar.</p>",
				Psychology: "<p>Steadfast, observant, unsentimental on the surface yet capable of profound quiet devotion—refusing to let embarrassment spoil Christmas Eve.</p>",
				Ideas:      "<p>Values Della infinitely above family heirlooms or pride; turns an ironic mishap into a gentle celebration over dinner.</p>",
				LifeBefore: "<p>Inherited a prized gold watch that belonged to his father and grandfather—so fine that King Solomon himself might have envied it.</p>",
				Conflict:   "<p>Burdened by a shrinking salary at twenty-two, he sells his sole ancestral treasure to give Della the one luxury she secretly dreamed of.</p>",
				Evolution:  "<p>Shifts from weary, coat-needing breadwinner into a smiling sage who laughs away the irony and puts the pork chops on the stove.</p>",
				Ocean: &model.OceanProfile{
					Openness:              56,
					Conscientiousness:     88,
					Extraversion:          40,
					Agreeableness:         92,
					Neuroticism:           30,
					ConscientiousnessNote: "Never late at seven o’clock; shoulders household responsibility quietly at twenty-two.",
					NeuroticismNote:       "Remarkably steady and gentle even when stunned by the double twist.",
				},
				Keywords: []string{"jim", "james"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Madame Sofronie", "<p>Large, too white, chilly proprietor of the second-floor hair-goods shop—unsentimental foil whose abrupt '$20' transaction contrasts starkly with Della’s trembling devotion.</p>", []string{"sofronie"}},
			{"The Magi (Biblical Wise Men)", "<p>Invoked by O. Henry’s narrator in the closing moral reflection as the inventors of Christmas gift-giving—ultimately surpassed in wisdom by Della and Jim.</p>", []string{"magi", "solomon", "sheba"}},
		},
		DefaultPOV:     "3rdOmniscient",
		DefaultPOVChar: -1,
		BaseDate:       time.Date(1905, 12, 24, 0, 0, 0, 0, time.UTC),
		DateStepDays:   0,
	}
	return installFromBlueprint(ctx, mgr, bp, chapters)
}

// installMonkeysPawSample builds Sample #10: W. W. Jacobs' gothic horror classic "The Monkey's Paw" (1902),
// showcasing the Faustian Bargain / "be careful what you wish for" archetype, 3-part escalating dread,
// OCEAN Big Five profiles, UK Ofcom phone & fine-grained Locations + Sub-locations, and Food & Drink.
func installMonkeysPawSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	chapters, err := loadGzippedChapters("monkeyspaw.json.gz")
	if err != nil {
		return nil, err
	}
	bp := sampleBlueprint{
		ProjectTitle: "The Monkey’s Paw (Sample)",
		Author:       "W. W. Jacobs",
		Language:     "en-gb",
		Dictionary:   []string{"Laburnam", "Lakesnam", "Maw", "Meggins", "fakir", "talisman", "parlour", "rubicund", "shillings"},
		Premise:      `<p>On a stormy night at isolated <b>Laburnam Villa</b>, retired soldier <b>Sergeant-Major Morris</b> reluctantly leaves behind a mummified Indian monkey’s paw said to grant three wishes—setting in motion a chilling <b>Faustian bargain</b> where every wish is fulfilled by fate in the cruellest possible way.</p>`,
		Fabula:       `<p><b>Part I:</b> Over chess and whisky by the fireside, Morris warns that an old fakir cursed the paw to prove fate rules human lives. Mr. White rescues it from the flames and wishes for £200 to clear his mortgage. <b>Part II:</b> The next day, a solemn representative from Maw and Meggins arrives: Herbert has been killed in the factory machinery, and the firm offers £200 in compensation. <b>Part III:</b> Ten days later, grief-maddened Mrs. White forces her husband to wish Herbert alive again; rhythmic knocking shakes the front door at midnight until Mr. White frantically whispers the third and final wish, leaving an empty, wind-swept road.</p>`,
		Setting:      `<p><b>Outskirts of an English town, circa 1902.</b> <b>Laburnam Villa</b> (No. 2 Lakesnam Road), one of only two occupied houses on a dark, slushy suburban lane—contrasting warm fireside domesticity against rain-lashed darkness, Maw and Meggins’ industrial factory, and a cold cemetery two miles away.</p>`,
		Strands: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"The Faustian Bargain & Fate’s Irony", "<p>The old fakir’s curse: meddling with fate delivers the exact letter of every wish at an unthinkable human cost.</p>", []string{"wish", "paw", "fate", "fakir", "two hundred", "talisman"}},
			{"Fireside Domesticity vs. Creeping Dread", "<p>The shift from cosy chess, knitting, and jokes to candleless midnight terror and the pounding front door.</p>", []string{"fire", "chess", "knock", "door", "bolt", "candle", "dark"}},
			{"Grief & Parental Desperation", "<p>Mrs. White’s unbearable loss driving her to demand the second wish despite her husband’s horror at what waits outside.</p>", []string{"herbert", "son", "cemetery", "grave", "mother", "wife"}},
		},
		Locations: []struct {
			Name, Nation, State, City, Desc string
			Keywords                        []string
		}{
			{"Laburnam Villa (2 Lakesnam Road)", "United Kingdom", "England", "Fulham / Suburbs", "<p>Small, isolated suburban villa on an unpaved, slushy road with only one other house let—warm and bright inside, yet eerily cut off from help when midnight falls.</p>", []string{"villa", "parlour", "fire", "chess", "stairs", "door", "gate", "road", "window"}},
			{"Maw and Meggins Factory", "United Kingdom", "England", "London", "<p>Industrial works where young Herbert White operates heavy machinery—and where fate claims his life to pay out £200.</p>", []string{"maw", "meggins", "machinery", "work"}},
			{"The New Cemetery (Two Miles Away)", "United Kingdom", "England", "Fulham / Suburbs", "<p>Damp burial ground two miles from Laburnam Villa where Herbert is laid to rest—making the midnight walk back to the front gate all the more terrifying.</p>", []string{"cemetery", "grave", "buried", "two miles"}},
		},
		LocationMeta: map[int]sampleLocMeta{
			0: {Address: "2 Lakesnam Road, Laburnam Villa", PostalCode: "SW6 5AB", Phone: "020 7946 0192", Coordinates: "51.4749, -0.2010", Purpose: "Isolated Suburban Family Home", SettingType: "both"},
			1: {Address: "Thames Industrial Wharf", PostalCode: "E14 9GE", Phone: "020 7946 0200", Coordinates: "51.5045, -0.0195", Purpose: "Heavy Machinery Works", SettingType: "interior"},
			2: {Address: "Old Parish Lane", PostalCode: "SW6 6XY", Coordinates: "51.4785, -0.2190", Purpose: "Suburban Burial Ground", SettingType: "exterior"},
		},
		SubLocations: []sampleSubLoc{
			{ParentIdx: 0, Name: "The Parlour & Fireside", Purpose: "Family Sitting Room", SettingType: "interior", Desc: "<p>Cosy drawn-blind parlour where Mr. White plays reckless chess, Morris tells tales of India over whisky, and the paw twists like a snake on the floor.</p>"},
			{ParentIdx: 0, Name: "The Front Door & Iron Gate", Purpose: "Threshold of Dread", SettingType: "both", Desc: "<p>Heavy bolted front door facing the flickering streetlamp—the boundary between safety and whatever knocks in the dark.</p>"},
		},
		Foods: []sampleFoodSpec{
			{
				Name:              "Fireside Whisky & Hot Water",
				Category:          "Drink & Beverage",
				Origin:            "Edwardian English Parlour",
				SensoryNotes:      "Steaming tumblers of strong whisky cut with kettle water, clinking beside a crackling coal fire on a wet night",
				StorySignificance: "Mr. White pours generous glasses to loosen Sergeant-Major Morris’s tongue—unwittingly coaxing out the fatal story of the monkey’s paw.",
				HTML:              "<p>Jacobs uses the warm ritual of kettle, whisky tumblers, and fireside hospitality to lull the Whites (and the reader) into false comfort before the horror begins.</p>",
			},
			{
				Name:              "The Whites’ Winter Breakfast & Tea",
				Category:          "Main Dish",
				Origin:            "Laburnam Villa Kitchen",
				SensoryNotes:      "Hot morning tea, toast, and bacon eaten in bright winter sunshine before Herbert walks off to work",
				StorySignificance: "Provides stark daylight contrast to Part I’s shadowy superstition—making the afternoon visitor from Maw and Meggins land like a thunderbolt.",
				HTML:              "<p>Herbert jokes cheerfully over breakfast about finding £200 tied up in a big bag on the bed—the last ordinary meal the family will ever share.</p>",
			},
		},
		MainChars: []mainCharSheet{
			{
				Name: "Mr. White",
				PersonalQA: map[int]string{
					0: "<p>Mr. White (first name never given).</p>", 1: "<p>White.</p>",
					2: "<p>Father (by Herbert).</p>", 3: "<p>Male.</p>",
					4: "<p>Sixties (white-haired, retired or semi-retired).</p>", 5: "<p>England.</p>",
					6: "<p>Laburnam Villa, 2 Lakesnam Road.</p>",
					7: "<p>Ordinary Victorian English schooling.</p>",
					8: "<p>Householder carrying a final £200 mortgage on Laburnam Villa.</p>",
					9: "<p>Modest middle-class comfort—has 'all he wants', yet still tempted by £200.</p>",
					10: "<p>Small suburban villa on a dark, muddy lane.</p>",
					11: "<p>Mortgaged owner (£200 remaining).</p>",
					12: "<p>Vigorous enough at the start; aged and trembling with horror by Part III.</p>",
				},
				Physionomy: "<p>Older English gentleman with white hair, animated expression, and a habit of blustering to hide chess blunders—reduced in Part III to a cold-sweating, shaking figure fumbling in the dark.</p>",
				Behaviors:  "<p>Plays impulsive, risky chess—foreshadowing his impulsive snatching of the monkey’s paw from the coals! Hospitable host who pours whisky freely, yet grasps the awful reality faster than his wife when the knocking begins.</p>",
				Sociology:  "<p>Deeply affectionate toward his wife and cheeky son Herbert; old friend of Sergeant-Major Morris.</p>",
				Psychology: "<p>Curious, impulsive, slightly stubborn—his chess-playing habit of 'putting his king into sharp and unnecessary perils' is his exact <i>hamartia</i> (tragic error).</p>",
				Ideas:      "<p>Half-sceptical of magic until fate collects its price; ultimately recognises that some doors must never be opened.</p>",
				LifeBefore: "<p>Lived a quiet, happy suburban life with his wife and devoted grown son Herbert.</p>",
				Conflict:   "<p>Torn between obeying his grief-shattered wife’s plea to revive their mutilated son and his own terror of what will step across the threshold.</p>",
				Evolution:  "<p>Moves from blithe, impulsive dabbler in fate to a broken, terrified man whose desperate third wish preserves what remains of his wife’s sanity.</p>",
				Ocean: &model.OceanProfile{
					Openness:              68,
					Conscientiousness:     38,
					Extraversion:          62,
					Agreeableness:         70,
					Neuroticism:           72,
					ConscientiousnessNote: "Reckless in chess and reckless with the paw—acts on impulse before weighing the peril.",
					NeuroticismNote:       "Overwhelmed by dread once the paw twists in his hand and the midnight knocks begin.",
				},
				Keywords: []string{"mr. white", "father", "old man"},
			},
			{
				Name: "Mrs. White",
				PersonalQA: map[int]string{
					0: "<p>Mrs. White (first name never given).</p>", 1: "<p>White.</p>",
					2: "<p>Mother (by Herbert).</p>", 3: "<p>Female.</p>",
					4: "<p>Sixties.</p>", 5: "<p>England.</p>",
					6: "<p>Laburnam Villa.</p>", 7: "<p>Traditional Victorian domestic education.</p>",
					8: "<p>Homemaker and devoted mother.</p>",
					9: "<p>Modest middle-class household.</p>",
					10: "<p>Laburnam Villa.</p>", 11: "<p>Co-resident with her husband.</p>",
					12: "<p>Placid and brisk in Part I; consumed by raw, sleepless grief in Part III.</p>",
				},
				Physionomy: "<p>White-haired, placid elderly lady knitting calmly by the fire in Part I; by Part III, wild-eyed, white-faced, and feverishly strong as she drags a chair to unbolt the front door.</p>",
				Behaviors:  "<p>Teases her husband gently, scolds Herbert playfully, and eagerly encourages wishing for four pairs of hands—before maternal grief transforms her into an unstoppable force at midnight.</p>",
				Sociology:  "<p>Warm heart of the White household; her whole joy is bound up in her only son Herbert.</p>",
				Psychology: "<p>Practical and sceptical in daylight, yet utterly blinded by motherly love and denial after Herbert’s death ('Do you think I fear the child I have nursed?').</p>",
				Ideas:      "<p>Refuses to accept finality—willing to defy death itself to hold her son again.</p>",
				LifeBefore: "<p>Spent decades raising Herbert in quiet contentment beside her husband.</p>",
				Conflict:   "<p>Cannot bear Herbert’s empty chair and forces her terrified husband to invoke the second wish.</p>",
				Evolution:  "<p>Transforms from tranquil knitter by the hearth into a tragic figure wailing in devastation at an empty road.</p>",
				Ocean: &model.OceanProfile{
					Openness:              54,
					Conscientiousness:     74,
					Extraversion:          56,
					Agreeableness:         78,
					Neuroticism:           84,
					NeuroticismNote:       "Shattered by grief into frantic, relentless desperation in Part III.",
				},
				Keywords: []string{"mrs. white", "old lady", "mother", "wife"},
			},
			{
				Name: "Herbert White",
				PersonalQA: map[int]string{
					0: "<p>Herbert.</p>", 1: "<p>White.</p>", 2: "<p>None.</p>", 3: "<p>Male.</p>",
					4: "<p>Twenties (grown working son living at home).</p>", 5: "<p>England.</p>",
					6: "<p>Laburnam Villa.</p>", 7: "<p>Technical/factory trade training.</p>",
					8: "<p>Machinery worker at Maw and Meggins.</p>",
					9: "<p>Working-class wages helping support his parents.</p>",
					10: "<p>Laburnam Villa.</p>", 11: "<p>Lives with his parents.</p>",
					12: "<p>Healthy, cheerful, and sharp-witted until killed in the factory machinery.</p>",
				},
				Physionomy: "<p>Bright, lively young Englishman with a mocking glint in his eye as he checkmates his father—contrasted horrifically with the unspoken state of his body ten days in the grave.</p>",
				Behaviors:  "<p>Witty, affectionate sceptic who teases his parents with <i>Arabian Nights</i> jokes, plays crisp chess, and ironically suggests wishing for the exact £200 sum that costs his life.</p>",
				Sociology:  "<p>Beloved only child whose warmth anchors Laburnam Villa.</p>",
				Psychology: "<p>Rational, good-humoured, playful—sees monstrous faces in the firelight as a joke, never imagining fate is listening.</p>",
				Ideas:      "<p>Thoroughly modern sceptic who laughs off 'soldier’s yarns' from India.</p>",
				LifeBefore: "<p>Devoted working son bringing cheer and financial support to his ageing parents.</p>",
				Conflict:   "<p>Unwittingly suggests the very first wish (£200) whose fulfilment destroys him.</p>",
				Evolution:  "<p>Moves from radiant, joking young man in Parts I–II to the unseen, knocking horror outside the front door in Part III.</p>",
				Ocean: &model.OceanProfile{
					Openness:              66,
					Conscientiousness:     72,
					Extraversion:          76,
					Agreeableness:         80,
					Neuroticism:           22,
					NeuroticismNote:       "Light-hearted, fearless sceptic right up to his last morning joke.",
				},
				Keywords: []string{"herbert", "son"},
			},
			{
				Name: "Sergeant-Major Morris",
				PersonalQA: map[int]string{
					0: "<p>Morris (first name unstated).</p>", 1: "<p>Morris.</p>",
					2: "<p>Sergeant-Major.</p>", 3: "<p>Male.</p>",
					4: "<p>Late forties to fifties (21 years’ army service in India).</p>", 5: "<p>England.</p>",
					6: "<p>Recently returned from India; visiting old friend Mr. White.</p>",
					7: "<p>Long British military career abroad.</p>",
					8: "<p>Retired Sergeant-Major.</p>", 9: "<p>Modest military pension.</p>",
					10: "<p>Lodgings after returning from abroad.</p>", 11: "<p>Traveller / visitor.</p>",
					12: "<p>Tall, burly, beady-eyed, visibly shaken whenever speaking of his own three wishes.</p>",
				},
				Physionomy: "<p>Tall, burly veteran with beady eyes and a rubicund face that pales starkly when the Whites ask what happened to his own wishes.</p>",
				Behaviors:  "<p>Loves sharing tall tales of wars, plagues, and marvels over whisky, yet turns dead serious and throws the paw onto the fire—though tellingly cannot bring himself to force it back in once Mr. White snatches it out.</p>",
				Sociology:  "<p>Old acquaintance of Mr. White and the sole link to the first owner whose third wish was for death.</p>",
				Psychology: "<p>Haunted, superstitious, and guilt-ridden—tries to warn his friend, yet still carried the cursed paw in his pocket all the way to Laburnam Villa.</p>",
				Ideas:      "<p>Convinced beyond doubt that 'if you keep it, don’t blame me for what happens'—fate punishes every attempt to cheat it.</p>",
				LifeBefore: "<p>Served twenty-one years in India, acquired the paw after its previous owner wished for death, and made three unspecified wishes that left him deeply scarred.</p>",
				Conflict:   "<p>Wants to destroy or discard the paw cleanly, yet lacks the resolve to stop his old friend from taking it.</p>",
				Evolution:  "<p>Acts as the classic gothic Herald/Warner whose grave warnings prove chillingly true after he leaves the house.</p>",
				Ocean: &model.OceanProfile{
					Openness:              72,
					Conscientiousness:     56,
					Extraversion:          68,
					Agreeableness:         58,
					Neuroticism:           66,
					NeuroticismNote:       "Visibly haunted by whatever horrors his own three wishes brought upon him.",
				},
				Keywords: []string{"morris", "sergeant", "soldier"},
			},
		},
		SecChars: []struct {
			Name, Desc string
			Keywords   []string
		}{
			{"Maw and Meggins Representative", "<p>Well-dressed, deeply uncomfortable gentleman who paces nervously outside Laburnam Villa’s gate three times before delivering the devastating news of Herbert’s death and the £200 payment.", []string{"stranger", "visitor", "gentleman", "maws", "meggins"}},
		},
		DefaultPOV:     "3rdOmniscient",
		DefaultPOVChar: -1,
		BaseDate:       time.Date(1902, 11, 14, 0, 0, 0, 0, time.UTC),
		DateStepDays:   1,
	}
	return installFromBlueprint(ctx, mgr, bp, chapters)
}
