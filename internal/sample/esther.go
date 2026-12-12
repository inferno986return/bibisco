package sample

import (
	"context"
	"fmt"
	"strings"

	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

// installEstherSample builds a complete Hebrew (RTL) sample project of the Book of Esther
// (מגילת אסתר) from the public-domain Westminster Leningrad Codex (all 10 chapters, 167 verses),
// complete with 9-section Hebrew character sheets, OCEAN Big Five personality profiles,
// locations, narrative strands, scene tags, Revision 2 demo, and an optional Purim Hamantaschen recipe appendix.
func installEstherSample(ctx context.Context, mgr *service.Manager) (*model.ProjectMeta, error) {
	chapters, err := loadGzippedChapters("esther.json.gz")
	if err != nil {
		return nil, err
	}

	projSvc := service.NewProjectService(mgr)
	meta, err := projSvc.Create(ctx, "מגילת אסתר — Book of Esther (Tanakh)", "התנ״ך — Westminster Leningrad Codex (Public Domain)", "he")
	if err != nil {
		return nil, err
	}

	for _, w := range []string{"אחשוורוש", "אסתר", "הדסה", "מרדכי", "המן", "ושתי", "שושן", "חרבונה", "זרש", "פורים", "ונהפוך", "אוזני המן", "Hamantaschen", "Mohn", "Lekvar"} {
		_ = projSvc.AddProjectDictionaryWord(ctx, w)
	}

	archSvc := service.NewArchitectureService(mgr)
	_, _ = archSvc.Save(ctx, "premise",
		`<p>בחצר המלוכה המפוארת של <b>שושן הבירה</b>, אישה יהודייה יתומה בשם <b>אסתר (הדסה)</b> נבחרת למלכת פרס ומדי ומסתירה את מוצאה בעצת דודה <b>מרדכי</b>. כאשר המשנה למלך <b>המן האגגי</b> מפיל פור וגוזר להשמיד את כל היהודים ביום אחד, אסתר נדרשת לסכן את חייה, לחשוף את זהותה ולהפוך את הגזירה על ראש יוזמה בדרמה מופתית של <i>״וְנַהֲפוֹךְ הוּא״</i>.</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "fabula",
		`<p><b>מערכה א׳ (פרקים א׳–ג׳):</b> משתאות אחשוורוש, הדחת המלכה ושתי, הכתרת אסתר, סיכול קשר בגתן ותרש בידי מרדכי, עליית המן האגגי והפלת הפור לגזירת י״ג באדר.</p>`+
			`<p><b>מערכה ב׳ (פרקים ד׳–ו׳):</b> מרדכי זועק בשער המלך; אסתר מתגברת על פחדה (<i>״וְכַאֲשֶׁר אָבַדְתִּי אָבָדְתִּי״</i>), מזמינה את המלך והמן לשני משתאות, ובלילה המכריע נודדת שנת המלך והמן נאלץ להרכיב את מרדכי ברחוב העיר.</p>`+
			`<p><b>מערכה ג׳ (פרקים ז׳–י׳):</b> במשתה השני אסתר חושפת את מזימת המן, המן נתלה על העץ שהכין למרדכי, איגרות חדשות מתירות ליהודים להתגונן, ויום הפורים נקבע לדורות כחג שמחה, משלוח מנות ומתנות לאביונים (ואוזני המן — רשות, אך מומלצות בחום!).</p>`,
		model.StatusDone)
	_, _ = archSvc.Save(ctx, "setting",
		`<p><b>האימפריה הפרסית (מאה ה־5 לפנה״ס):</b> 127 מדינות מהודו ועד כוש, ובמרכזן ארמון החורף המלכותי ב<b>שושן הבירה</b> — חצרות שיש ותכלת, בית הנשים, שער המלך וגינת ביתן המלך. יצירת מופת ספרותית שבה שמו של ה׳ אינו נזכר במפורש, וההשגחה פועלת מאחורי הקלעים דרך צירופי מקרים והיפוך דרמטי (<i>Peripeteia</i>).</p>`+
			`<p><i>הערת פורים:</i> אוזני המן הן רשות לגמרי, אבל השארנו לכם מתכון מסורתי ומדויק בפרק הנספח בסוף הפרויקט (בעברית ובאנגלית)!</p>`,
		model.StatusDone)

	strandSvc := service.NewStrandService(mgr)
	sReversal, _ := strandSvc.Create(ctx, "ונהפוך הוא — היפוך הגורל (Peripeteia)")
	_, _ = strandSvc.Update(ctx, sReversal.ID, sReversal.Name,
		`<p>החוט המרכזי של המגילה: כל כלי שהמן מכין להשמדת מרדכי והיהודים — הפור, סוס המלך, העץ בגובה חמישים אמה, וטבעת המלך — מתהפך בדיוק נגדו.</p>`,
		model.StatusDone)
	sIdentity, _ := strandSvc.Create(ctx, "זהות נסתרת ואומץ לב")
	_, _ = strandSvc.Update(ctx, sIdentity.ID, sIdentity.Name,
		`<p>המסע הפנימי של אסתר מיתומה פסיבית המסתירה את עמה ומולדתה למלכה אמיצה ואסטרטגית המכריזה בגלוי על זהותה ברגע האמת.</p>`,
		model.StatusDone)
	sCourt, _ := strandSvc.Create(ctx, "חצר המלוכה, משתאות וגזירות")
	_, _ = strandSvc.Update(ctx, sCourt.ID, sCourt.Name,
		`<p>המשתאות החוזרים, חוקי פרס ומדי שאין להשיב, והאירוניה הפוליטית של אימפריה עצומה המנוהלת בין גביע יין לטבעת חותם.</p>`,
		model.StatusDone)

	locSvc := service.NewLocationService(mgr)
	locPalace, _ := locSvc.CreateWithParent(ctx, nil, "שושן הבירה — ארמון המלך", "פרס ומדי", "עילם", "שושן", "ארמון מלוכה ובירה אימפריאלית", "both")
	_, _ = locSvc.UpdateDetails(ctx, locPalace.ID, service.LocationUpdateInput{
		Location:        locPalace.Location,
		Nation:          locPalace.Nation,
		State:           locPalace.State,
		City:            locPalace.City,
		Address:         "אקרופוליס שושן (שוש העתיקה)",
		Coordinates:     "32.1890, 48.2436",
		BuildingPurpose: "ארמון מלוכה ובירה אימפריאלית",
		SettingType:     "both",
		HTML:            `<p>הארמון המלכותי המפואר של אחשוורוש: עמודי שש, רצפת בהט ושש ודר וסוחרת, כלי זהב ושרביט הזהב בחצר הפנימית.</p>`,
		Status:          model.StatusDone,
	})
	// Hierarchical Sub-locations nested cleanly under Shushan Royal Palace!
	locGate, _ := locSvc.CreateWithParent(ctx, &locPalace.ID, "שער המלך", "", "", "", "שער פיקוח, משפט ומודיעין", "exterior")
	_, _ = locSvc.UpdateDetails(ctx, locGate.ID, service.LocationUpdateInput{
		ParentID:        &locPalace.ID,
		Location:        locGate.Location,
		Nation:          locGate.Nation,
		State:           locGate.State,
		City:            locGate.City,
		BuildingPurpose: "שער פיקוח, משפט ומודיעין",
		SettingType:     "exterior",
		HTML:            `<p>צומת השלטון והמודיעין שבו יושב מרדכי, שומע את קשר בגתן ותרש, מסרב לכרוע להמן, ולובש שק ואפר בעת הגזירה.</p>`,
		Status:          model.StatusDone,
	})
	locHarem, _ := locSvc.CreateWithParent(ctx, &locPalace.ID, "בית הנשים", "", "", "", "אגף מגורי הנשים והתמרוקים", "interior")
	_, _ = locSvc.UpdateDetails(ctx, locHarem.ID, service.LocationUpdateInput{
		ParentID:        &locPalace.ID,
		Location:        locHarem.Location,
		Nation:          locHarem.Nation,
		State:           locHarem.State,
		City:            locHarem.City,
		BuildingPurpose: "אגף מגורי הנשים והתמרוקים",
		SettingType:     "interior",
		HTML:            `<p>אגף הנשים בארמון תחת השגחת חגיי שומר הנשים, שם שוהה אסתר שנים־עשר חודש לפני שתיקרא אל המלך.</p>`,
		Status:          model.StatusDone,
	})
	locBanquet, _ := locSvc.CreateWithParent(ctx, &locPalace.ID, "חצר ביתן המלך — אולם המשתה", "", "", "", "גינת ביתן המלך ואולם המשתאות", "both")
	_, _ = locSvc.UpdateDetails(ctx, locBanquet.ID, service.LocationUpdateInput{
		ParentID:        &locPalace.ID,
		Location:        locBanquet.Location,
		Nation:          locBanquet.Nation,
		State:           locBanquet.State,
		City:            locBanquet.City,
		BuildingPurpose: "גינת ביתן המלך ואולם המשתאות",
		SettingType:     "both",
		HTML:            `<p>חדר משתה היין שבו אסתר מארחת את אחשוורוש ואת המן פעמיים ומובילה ביד אמן לחשיפת המזימה.</p>`,
		Status:          model.StatusDone,
	})
	locHamanHouse, _ := locSvc.CreateWithParent(ctx, nil, "בית המן האגגי", "פרס ומדי", "עילם", "שושן", "אחוזת שר פרטית", "both")
	_, _ = locSvc.UpdateDetails(ctx, locHamanHouse.ID, service.LocationUpdateInput{
		Location:        locHamanHouse.Location,
		Nation:          locHamanHouse.Nation,
		State:           locHamanHouse.State,
		City:            locHamanHouse.City,
		BuildingPurpose: "אחוזת שר פרטית",
		SettingType:     "both",
		HTML:            `<p>אחוזת המן, שם הוא מתפאר בעושרו בפני זרש אשתו ואוהביו ומקים בחצר עץ בגובה חמישים אמה — שיועבר לבסוף לשימושו שלו.</p>`,
		Status:          model.StatusDone,
	})

	// Food & Drink entries (including the Purim Hamantaschen recipe & Royal Persian Wine Banquet!)
	populateSampleFoods(ctx, mgr, []sampleFoodSpec{
		{
			Name:              "אוזני המן — Purim Hamantaschen (Optional!)",
			Category:          "Holiday & Ritual Food",
			Origin:            "מסורת פורים יהודית (Jewish Purim Tradition)",
			SensoryNotes:      "בצק חמאה פריך בניחוח הדרים ווניל עם מלית פרג מתוקה, משמש או שוקולד",
			StorySignificance: "מסמל את מפלת המן ואת השמחה וההיפוך של פורים (אוזני המן רשות לגמרי — אבל טעימות במיוחד לצד קריאת המגילה!).",
			RecipeNotes:       "350g flour, 100g icing sugar, 200g cold butter, 1 egg + 1 yolk, citrus zest, 1 tsp vanilla, pinch of salt. Fillings: sweet mohn (poppy seed), lekvar (prune), apricot jam, or dark chocolate. Chill shaped triangles 20 min before baking at 180°C (350°F) for 12–15 min!",
			HTML:              "<p>מאפה משולש מסורתי לחג הפורים (<i>אוזני המן / Hamantaschen</i>). המתכון המלא בעברית ובאנגלית מופיע גם בפרק הנספח של הפרויקט.</p>",
		},
		{
			Name:              "משתה היין המלכותי — Royal Wine of Shushan",
			Category:          "Feast & Banquet",
			Origin:            "ארמון שושן, פרס ומדי",
			SensoryNotes:      "יין מלכות רב כיד המלך, מוגש בכלי זהב שונים מכלים לכלים, לצד פירות ותבלינים פרסיים",
			StorySignificance: "המגילה נפתחת במשתה בן 180 יום ומוכרעת בשני משתאות היין של אסתר — אוכל ויין הם זירת הכוח האמיתית בחצר אחשוורוש.",
			HTML:              "<p>כל נקודת מפנה במגילת אסתר מתרחשת סביב שולחן המשתה: הדחת ושתי, הכתרת אסתר, הסכמת המלך להמן, וחשיפתו הדרמטית של המן במשתה השני.</p>",
		},
	})

	charSvc := service.NewCharacterService(mgr)

	mcEsther, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "אסתר המלכה (הדסה)",
		PersonalQA: map[int]string{
			0: "<p>הדסה (שמה העברי) / אסתר (שמה הפרסי, מלשון הסתרה וכוכב).</p>",
			1: "<p>בת אביחיל, משבט בנימין.</p>",
			2: "<p>המלכה אסתר.</p>",
			3: "<p>נקבה.</p>",
			4: "<p>אישה צעירה בראשית שנות העשרים לחייה.</p>",
			5: "<p>גלות בבל / פרס.</p>",
			6: "<p>בית מרדכי בשושן, ובהמשך ארמון המלך בשושן הבירה.</p>",
			7: "<p>חינוך מסורתי ואצילי בבית דודה מרדכי, לצד בקיאות מהירה בגינוני חצר המלוכה הפרסית.</p>",
			8: "<p>מלכת האימפריה הפרסית ומדי.</p>",
			9: "<p>יתומה צנועה שהפכה לשליטה בעלת השפעה עצומה בחצר המלוכה.</p>",
			10: "<p>בית המלכות בארמון שושן.</p>",
			11: "<p>מתגוררת בארמון המלך.</p>",
			12: "<p>בריאה ובעלת חוסן נפשי; עומדת בצום מלא של שלושה ימים ולילות לפני כניסתה אל המלך.</p>",
		},
		Physionomy: "<p>יפת תואר וטובת מראה, נושאת חן וחסד בעיני כל רואיה בלי תכשיטים מוגזמים; בלבוש מלכותה ניכרים איפוק, הדר ושלווה.</p>",
		Behaviors:  "<p>מקשיבה היטב, בוחרת מילים בקפידה ופועלת בתזמון מדויק. אינה מתפרצת בכעס אלא בונה אמון וסקרנות באמצעות שני משתאות מחושבים.</p>",
		Sociology:  "<p>בת דודו ומאומצתו של מרדכי היהודי; אהובה על חגיי, על נערותיה ועל המלך אחשוורוש, ומצליחה לגשר בין נאמנותה לעמה לבין מעמדה כמלכה.</p>",
		Psychology: "<p>דיפלומטית, זהירה ואמפתית בראשית הדרך; תחת משבר קיומי מתגלים בה קור רוח, אסטרטגיה חדה ומסירות נפש נדירה.</p>",
		Ideas:      "<p>מבינה כי תפקידה ומעמדה אינם מקריים (<i>״וּמִי יוֹדֵעַ אִם־לְעֵת כָּזֹאת הִגַּעַתְּ לַמַּלְכוּת״</i>), ומאחדת את הקהילה בצום ובאחריות הדדית.</p>",
		LifeBefore: "<p>יתומה מאב ומאם שגדלה באהבה ובצניעות בבית דודה מרדכי בשושן עד שנלקחה בעל כורחה לבית הנשים של אחשוורוש.</p>",
		Conflict:   "<p>כניסה אל המלך ללא קריאה דינה מוות — אסתר צריכה לבחור בין שתיקה בטוחה בארמון לבין סיכון חייה להצלת עמה.</p>",
		Evolution:  "<p>מצעירה מצייתת ופסיבית (״נלקחת״) היא צומחת למנהיגה יוזמת שנותנת פקודות למרדכי, מתמרנת את המלך והמן, וכותבת איגרות לדורות.</p>",
		Ocean: &model.OceanProfile{
			Openness:              72,
			Conscientiousness:     86,
			Extraversion:          54,
			Agreeableness:         78,
			Neuroticism:           38,
			OpennessNote:          "קוראת במהירות את כללי החצר ומוצאת פתרונות יצירתיים ומפתיעים.",
			ConscientiousnessNote: "מתכננת בשלבים (צום של שלושה ימים, שני משתאות) ולא מאבדת שליטה.",
			ExtraversionNote:      "מאופקת ובוחרת מתי לשתוק ומתי לדבר בפני כולם.",
			AgreeablenessNote:     "נושאת חן בעיני כל רואיה, אך תקיפה ובלתי מתפשרת מול רשע.",
			NeuroticismNote:       "חוששת בתחילה מהחוק הקטלני, אך הופכת לשלווה ונחושה ברגע ההכרעה.",
		},
	})

	mcMordecai, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "מרדכי היהודי",
		PersonalQA: map[int]string{
			0: "<p>מרדכי.</p>",
			1: "<p>בן יאיר בן שמעי בן קיש איש ימיני (שבט בנימין).</p>",
			2: "<p>מרדכי היהודי / המשנה למלך אחשוורוש.</p>",
			3: "<p>זכר.</p>",
			4: "<p>מבוגר ומנוסה (שנות החמישים לחייו).</p>",
			5: "<p>ירושלים (מגלות יכניה) / שושן.</p>",
			6: "<p>שושן הבירה.</p>",
			7: "<p>חכם, בקיא בשפות חצר המלוכה (מבין את שפת בגתן ותרש) ובחוקי האימפריה.</p>",
			8: "<p>איש ציבור בשער המלך, ולבסוף המשנה למלך אחשוורוש.</p>",
			9: "<p>אמיד ומכובד בקהילת שושן; בסוף המגילה בעל בית המן ומעמד מלכותי.</p>",
			10: "<p>בית בשושן ובסוף ארמון המשנה למלך.</p>",
			11: "<p>בעל בית בשושן.</p>",
			12: "<p>איתן, חד מחשבה ועמיד בלחץ.</p>",
		},
		Physionomy: "<p>מבוגר בעל הדרת פנים; נראה בשער המלך בבגדי יום־יום, אחר כך בשק ואפר, ולבסוף בלבוש מלכות תכלת וחור ועטרת זהב גדולה.</p>",
		Behaviors:  "<p>יושב קבוע בשער המלך ומתהלך יום־יום לפני חצר בית הנשים לדרוש בשלום אסתר. אינו כורע ואינו משתחווה להמן בשום תנאי.</p>",
		Sociology:  "<p>דודה ומאמצה המסור של אסתר; מקובל על רוב אחיו, דורש טוב לעמו ודובר שלום לכל זרעו.</p>",
		Psychology: "<p>בעל עמוד שדרה מוסרי בלתי מתפשר, סבלני, דרוך ובעל ראייה היסטורית רחבה.</p>",
		Ideas:      "<p>אמונה שקטה שרווח והצלה יעמדו ליהודים ממקום אחר, אך חובה על האדם לפעול באומץ ולא להסתתר.</p>",
		LifeBefore: "<p>מגולי ירושלים בשושן הבירה שאימץ את בת דודו היתומה הדסה כבת.</p>",
		Conflict:   "<p>עקרונותיו הדתיים והמוסריים מביאים אותו להתנגשות חזיתית עם המן, המסכנת את עמו כולו.</p>",
		Evolution:  "<p>ממשקיף נאמן בשער המלך הוא הופך לשותף פעיל של אסתר בהצלת העם ולמשנה למלך המתקן את ימי הפורים.</p>",
		Ocean: &model.OceanProfile{
			Openness:              64,
			Conscientiousness:     92,
			Extraversion:          58,
			Agreeableness:         60,
			Neuroticism:           28,
			OpennessNote:          "שולט בשפות, בקיא בפוליטיקה אימפריאלית ומסתגל במהירות למציאות משתנה.",
			ConscientiousnessNote: "עקבי להפליא — מתעד, מזהיר את המלך ומתקן תקנות מסודרות לדורות.",
			ExtraversionNote:      "נוכחות ציבורית שקטה וסמכותית בשער המלך.",
			AgreeablenessNote:     "מסור לעמו ולאסתר, אך אינו נכנע ללחץ חברתי או חנופה להמן.",
			NeuroticismNote:       "יציב ובעל אמונה עמוקה גם בעיצומו של אבל וגזירת שמד.",
		},
	})

	mcHaman, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "המן האגגי",
		PersonalQA: map[int]string{
			0: "<p>המן.</p>",
			1: "<p>בן המדתא האגגי.</p>",
			2: "<p>צורר היהודים / איש צר ואויב.</p>",
			3: "<p>זכר.</p>",
			4: "<p>שנות הארבעים לחייו.</p>",
			5: "<p>האימפריה הפרסית (מיוחס לאגג מלך עמלק).</p>",
			6: "<p>אחוזה מפוארת בשושן הבירה.</p>",
			7: "<p>פוליטיקאי חצר ממולח היודע לנצל פחדים ותאוות של שליטים.</p>",
			8: "<p>המשנה למלך ומעל כל השרים.</p>",
			9: "<p>עשיר מופלג המציע עשרת אלפים כיכר כסף לגנזי המלך.</p>",
			10: "<p>אחוזה רחבת ידיים בשושן.</p>",
			11: "<p>בעל אחוזה שמועברת לבסוף לאסתר ומרדכי.</p>",
			12: "<p>בריא גופנית אך רדוף זעם אובססיבי ופגיעות נרקיסיסטית.</p>",
		},
		Physionomy: "<p>לבוש פאר של משנה למלך, אך פניו מתלהטות מחימה ברגע שהוא רואה אדם אחד שאינו כורע לו; בסוף הסיפור פניו חפויות בבושה ואימה.</p>",
		Behaviors:  "<p>מתרברב בעושרו, בעשרת בניו ובכבודו בפני אשתו ואוהביו; מפיל פור אמוני־גורלי ומשחד את המלך במילים מעורפלות.</p>",
		Sociology:  "<p>מוקף בזרש אשתו וב״אוהביו״ המחמיאים לו, אך נטוש ברגע שנפילתו מתחילה — אפילו יועציו חוזים את מפלתו.</p>",
		Psychology: "<p>נרקיסיזם קיצוני וריקנות פנימית: <i>״וְכָל־זֶה אֵינֶנּוּ שֹׁוֶה לִי בְּכָל־עֵת אֲשֶׁר אֲנִי רֹאֶה אֶת־מָרְדֳּכַי הַיְּהוּדִי יוֹשֵׁב בְּשַׁעַר הַמֶּלֶךְ״</i>.</p>",
		Ideas:      "<p>תפיסת כוח מוחלט, שנאה קבוצתית ושכרון אגו — מאמין שהמלך לא יחפוץ ביקר איש זולתו.</p>",
		LifeBefore: "<p>עלה לגדולה בחצר אחשוורוש ונישא מעל כל השרים בלי הסבר רשמי.</p>",
		Conflict:   "<p>סירובו השקט של מרדכי לכרוע לו הופך את כל כוחו ועושרו לחסרי טעם בעיניו, ודוחף אותו לקיצוניות הרסנית.</p>",
		Evolution:  "<p>היפוך טרגי־קומי מוחלט: משיא הכבוד בשער המלך להובלת אויבו על סוס המלך, ולבסוף לתלייה על העץ שהכין בעצמו.</p>",
		Ocean: &model.OceanProfile{
			Openness:              36,
			Conscientiousness:     62,
			Extraversion:          78,
			Agreeableness:         8,
			Neuroticism:           88,
			OpennessNote:          "צר אופקים, שבוי באמונות טפלות (הפלת הפור) ובעלבון אישי.",
			ConscientiousnessNote: "מתכנן ביורוקרטית את האיגרות והעץ, אך מאבד שיקול דעת בגלל אגו.",
			ExtraversionNote:      "צמא למעמד, השתחוויות, משתאות והתרברבות פומבית.",
			AgreeablenessNote:     "אכזרי, נקמני וחסר אמפתיה לחלוטין — מוכן להשמיד עם שלם בגלל אדם אחד.",
			NeuroticismNote:       "אגו שביר ביותר: מתנדנד בשניות משמחה שיכורה (״שמח וטוב לב״) לחימה וייאוש מוחלט.",
		},
	})

	mcKing, _ := populateMainCharacter(ctx, charSvc, mainCharSheet{
		Name: "המלך אחשוורוש",
		PersonalQA: map[int]string{
			0: "<p>אחשוורוש (מזוהה לרוב עם חשיארשא / Xerxes I).</p>",
			1: "<p>שושלת המלכים הפרסית.</p>",
			2: "<p>המלך המולך מהודו ועד כוש על 127 מדינות.</p>",
			3: "<p>זכר.</p>",
			4: "<p>שנות השלושים־ארבעים לחייו.</p>",
			5: "<p>פרס.</p>",
			6: "<p>ארמון שושן הבירה.</p>",
			7: "<p>שליט אבסולוטי המסתמך על שבעת שריו ויועציו בכל הכרעה.</p>",
			8: "<p>מלך האימפריה הפרסית ומדי.</p>",
			9: "<p>עושר כמעט אינסופי של אימפריית 127 המדינות.</p>",
			10: "<p>ארמון שושן המפואר.</p>",
			11: "<p>בעל הארמון והאימפריה.</p>",
			12: "<p>בריא אך סובל מנדודי שינה בלילה המכריע.</p>",
		},
		Physionomy: "<p>שליט עטור פאר המציג את עושר כבוד מלכותו במשך 180 יום, אוחז בשרביט הזהב על כס מלכותו.</p>",
		Behaviors:  "<p>עורך משתאות ענק, פועל באימפולסיביות ביין ובכעס, מוסר את טבעת החותם שלו בלי לקרוא את הפרטים, ומתהפך בחדות כשפוגעים בכבודו.</p>",
		Sociology:  "<p>מוקף ביועצים, סריסים ומשרתים — וקל מאוד להשפעה בידי מי שמדבר אליו אחרון ובחכמה.</p>",
		Psychology: "<p>נהנתן, חם מזג, נדיב בראוותנות אך חסר עמוד שדרה קבלת החלטות; מתעורר לפעולה רק כשמניחים את המציאות מול עיניו.</p>",
		Ideas:      "<p>מקדש את הכבוד המלכותי, את ההופעה החיצונית ואת חוקי פרס ומדי שאין לבטלם (לכן נדרש צו נגדי במקום ביטול).</p>",
		LifeBefore: "<p>ירש אימפריה אדירה ומבקש לבסס את מעמדו ונאמנות שריו באמצעות משתאות ראווה.</p>",
		Conflict:   "<p>אינו מבחין שיועצו הקרוב משקר לו ומוכר לו את השמדת עמה של מלכתו שלו.</p>",
		Evolution:  "<p>משליט פזיז ומנותק המוסר טבעת חותם בעיניים עצומות, הוא מתפכח (בעזרת נדודי השינה וחכמת אסתר) ומעביר את הטבעת למרדכי.</p>",
		Ocean: &model.OceanProfile{
			Openness:              52,
			Conscientiousness:     26,
			Extraversion:          88,
			Agreeableness:         48,
			Neuroticism:           72,
			OpennessNote:          "אוהב פאר, חגיגות ורעיונות חדשים מיועציו, אך אינו מעמיק לבדוק אותם.",
			ConscientiousnessNote: "אימפולסיבי — חותם על גזירת השמדה בלי לשאול אפילו באיזה עם מדובר.",
			ExtraversionNote:      "מלך המשתאות: 180 יום ועוד 7 ימים של אירוח ראוותני.",
			AgreeablenessNote:     "נדיב בהבטחות (״עד חצי המלכות״), אך אכזר כשהגאווה שלו נפגעת.",
			NeuroticismNote:       "תנודתי, קצר רוח ומהיר לכעוס (מגרש את ושתי, קם בחימה לגינת הביתן).",
		},
	})

	scVashti, _ := charSvc.CreateSecondary(ctx, "המלכה ושתי")
	_, _ = charSvc.UpdateSecondary(ctx, scVashti.ID, scVashti.Name,
		`<p>המלכה הראשונה העורכת משתה נשים בבית המלכות ומסרבת להופיע לראווה בפני משתה השרים השיכורים — סירוב שמניע את כל עלילת המגילה.</p>`,
		model.StatusDone)
	scZeresh, _ := charSvc.CreateSecondary(ctx, "זרש אשת המן")
	_, _ = charSvc.UpdateSecondary(ctx, scZeresh.ID, scZeresh.Name,
		`<p>יועצתו החדה והאכזרית של המן המציעה להקים את עץ חמישים האמה — והראשונה להבין ש״אם מזרע היהודים מרדכי... לא תוכל לו כי נפול תיפול לפניו״.</p>`,
		model.StatusDone)
	scHarbonah, _ := charSvc.CreateSecondary(ctx, "חרבונה")
	_, _ = charSvc.UpdateSecondary(ctx, scHarbonah.ID, scHarbonah.Name,
		`<p>אחד משבעת הסריסים המציין בתזמון מושלם בפני המלך את העץ שהכין המן למרדכי (״גם הנה העץ...״), ובכך חותם את גורלו של המן.</p>`,
		model.StatusDone)
	scHegai, _ := charSvc.CreateSecondary(ctx, "חגיי שומר הנשים ובגתן ותרש")
	_, _ = charSvc.UpdateSecondary(ctx, scHegai.ID, scHegai.Name,
		`<p>חגיי המטיב עם אסתר בבית הנשים, וצמד הסריסים הקושרים בגתן ותרש שסיכול מזימתם בידי מרדכי נכתב בספר הזיכרונות ומציל אותו בפרק ו׳.</p>`,
		model.StatusDone)

	refEsther := model.CharacterRef{Kind: "main", ID: mcEsther.ID}
	refMordecai := model.CharacterRef{Kind: "main", ID: mcMordecai.ID}
	refHaman := model.CharacterRef{Kind: "main", ID: mcHaman.ID}
	refKing := model.CharacterRef{Kind: "main", ID: mcKing.ID}
	refVashti := model.CharacterRef{Kind: "secondary", ID: scVashti.ID}
	refZeresh := model.CharacterRef{Kind: "secondary", ID: scZeresh.ID}
	refHarbonah := model.CharacterRef{Kind: "secondary", ID: scHarbonah.ID}
	refHegai := model.CharacterRef{Kind: "secondary", ID: scHegai.ID}

	chReasons := []string{
		"<p>חשיפת עולם הארמון המופרז, אופיו האימפולסיבי של אחשוורוש, והדחת ושתי שפותחת את הכיסא לאסתר.</p>",
		"<p>הכתרת אסתר תוך הסתרת זהותה, ושתילת ״אקדח צ׳כוב״ המכריע: מרדכי מציל את המלך מקשר בגתן ותרש וזה נרשם בספר דברי הימים.</p>",
		"<p>המחולל הדרמטי (Catalyst): עליית המן, סירובו של מרדכי לכרוע, הפלת הפור והפצת גזירת ההשמדה לכל האימפריה.</p>",
		"<p>נקודת המפנה הפנימית של אסתר: מרדכי מטלטל אותה מן השתיקה, והיא בוחרת ליטול אחריות ולהסתכן למען עמה.</p>",
		"<p>תכנית הפעולה של אסתר במשתה הראשון מול יהירותו המשתוללת של המן המקים את העץ בגובה חמישים אמה.</p>",
		"<p>נקודת האמצע וההיפוך הקומי־דרמטי (Peripeteia): נדודי שנת המלך מובילים להרכבת מרדכי בידי המן עצמו.</p>",
		"<p>השיא הדרמטי: אסתר חושפת את זהותה ואת המן במשתה השני, וחרבונה מצביע על העץ.</p>",
		"<p>תמרון משפטי חכם: מכיוון שאין להשיב צו פרסי, מרדכי ואסתר מנסחים צו נגדי המתיר ליהודים להתאגד ולהתגונן.</p>",
		"<p>התרת העלילה (״וְנַהֲפוֹךְ הוּא״), ניצחון היהודים ומיסוד חג הפורים, משלוח מנות ומתנות לאביונים.</p>",
		"<p>אפילוג תנ״כי קצר ומלכותי המסכם את גדולתו של מרדכי ודאגתו לשלום עמו.</p>",
	}

	chNotes := []string{
		"<p>שימו לב לאירוניה: המלך שמפגין שליטה על 127 מדינות אינו מצליח לשלוט אפילו באשתו.</p>",
		"<p>נרשם בספר דברי הימים — הכנה מדויקת לנדודי השינה בפרק ו׳.</p>",
		"<p>הפסוק האחרון בפרק (״והמלך והמן ישבו לשתות והעיר שושן נבוכה״) יוצר ניגוד חד בין אדישות הארמון לחרדת הרחוב.</p>",
		"<p>פרק זה כולל <b>גרסה 2 (Revision 2)</b> להדגמת עבודה עם גרסאות בטקסט עברי מימין לשמאל (RTL).</p>",
		"<p>מדוע אסתר דוחה את בקשתה למשתה שני? כדי לערער את ביטחונו של המן ולתת לנדודי השינה של הלילה לפעול.</p>",
		"<p>דוגמה מובהקת ל־<i>Peripeteia</i> של אריסטו (ראו מדור <b>טיפים לכתיבה</b> בסרגל הצד!).</p>",
		"<p>שיא המתח: אסתר שומרת את השם ״המן הרע הזה״ ממש לסוף המשפט.</p>",
		"<p>שימו לב להדהוד של פרק ג׳: אותן טבעות, אותם רצים, אותם סופרים — אך במסר הפוך לחלוטין.</p>",
		"<p>פורים: ארבע מצוות החג — מקרא מגילה, משתה ושמחה, משלוח מנות ומתנות לאביונים. אוזני המן הן תוספת מסורתית טעימה (ראו פרק 11!).</p>",
		"<p>סיום המגילה התנ״כית (167 פסוקים סך הכול לפי המסורה).</p>",
	}

	chLocations := []int64{
		locPalace.ID,     // Ch 1
		locHarem.ID,      // Ch 2
		locGate.ID,       // Ch 3
		locGate.ID,       // Ch 4
		locBanquet.ID,    // Ch 5
		locPalace.ID,     // Ch 6
		locBanquet.ID,    // Ch 7
		locPalace.ID,     // Ch 8
		locPalace.ID,     // Ch 9
		locPalace.ID,     // Ch 10
	}

	chChars := [][]model.CharacterRef{
		{refKing, refVashti},                                         // Ch 1
		{refEsther, refMordecai, refKing, refHegai},                  // Ch 2
		{refHaman, refMordecai, refKing},                             // Ch 3
		{refEsther, refMordecai},                                     // Ch 4
		{refEsther, refKing, refHaman, refZeresh},                    // Ch 5
		{refKing, refHaman, refMordecai, refZeresh},                  // Ch 6
		{refEsther, refKing, refHaman, refHarbonah},                  // Ch 7
		{refEsther, refMordecai, refKing},                            // Ch 8
		{refEsther, refMordecai, refKing},                            // Ch 9
		{refMordecai, refKing},                                       // Ch 10
	}

	chStrands := [][]int64{
		{sCourt.ID},                         // Ch 1
		{sIdentity.ID, sCourt.ID},           // Ch 2
		{sCourt.ID, sReversal.ID},           // Ch 3
		{sIdentity.ID},                      // Ch 4
		{sIdentity.ID, sCourt.ID},           // Ch 5
		{sReversal.ID, sCourt.ID},           // Ch 6
		{sReversal.ID, sIdentity.ID},        // Ch 7
		{sReversal.ID, sCourt.ID},           // Ch 8
		{sReversal.ID, sIdentity.ID},        // Ch 9
		{sReversal.ID},                      // Ch 10
	}

	chSvc := service.NewChapterService(mgr)
	sceneSvc := service.NewSceneService(mgr)

	for i, rch := range chapters {
		ch, err := chSvc.Create(ctx, rch.Title)
		if err != nil {
			return nil, err
		}
		if i < len(chReasons) {
			_, _ = chSvc.SaveReason(ctx, ch.ID, chReasons[i], model.StatusDone)
		}
		if i < len(chNotes) {
			_, _ = chSvc.SaveNotes(ctx, ch.ID, chNotes[i])
		}
		for _, rsc := range rch.Scenes {
			sc, err := sceneSvc.Create(ctx, ch.ID, rsc.Title)
			if err != nil {
				return nil, err
			}
			if _, err := sceneSvc.SaveActiveContent(ctx, sc.ID, rsc.HTML, model.StatusDone); err != nil {
				return nil, err
			}
			lid := locPalace.ID
			if i < len(chLocations) {
				lid = chLocations[i]
			}
			var chars []model.CharacterRef
			if i < len(chChars) {
				chars = chChars[i]
			}
			var strands []int64
			if i < len(chStrands) {
				strands = chStrands[i]
			}
			_, _ = sceneSvc.UpdateActiveTags(ctx, sc.ID, service.SceneTagsInput{
				LocationID:    &lid,
				POVType:       "3rdOmniscient",
				SceneTime:     fmt.Sprintf("מגילת אסתר — פרק %d", i+1),
				TimeGregorian: false,
				CharacterRefs: chars,
				StrandIDs:     strands,
			})
			// Add Revision 2 demo on Chapter 4 (Esther's decisive turning point)
			if i == 3 {
				_, _ = sceneSvc.CreateRevision(ctx, sc.ID)
			}
		}
	}

	// Bonus Chapter 11: Optional Purim Hamantaschen Recipe (Hebrew + English!)
	recipeCh, err := chSvc.Create(ctx, "נספח פורים — מתכון אוזני המן (Hamantaschen Recipe — Optional!)")
	if err == nil {
		_, _ = chSvc.SaveReason(ctx, recipeCh.ID,
			"<p>אוזני המן הן רשות לגמרי בפורים — אבל אם כבר קוראים את מגילת אסתר, אי אפשר להשאיר את הפרויקט בלי מתכון מנצח לאוזני המן פריכות שלא נפתחות בתנור!</p>",
			model.StatusDone)
		_, _ = chSvc.SaveNotes(ctx, recipeCh.ID,
			"<p><b>Pro Tip:</b> Hamantaschen are strictly optional! If you do bake them, chill the shaped triangles for 20 minutes before baking so the corners hold their crisp triangular shape.</p>")

		heRecipeHTML := strings.Join([]string{
			"<p><b>אוזני המן קלאסיות ופריכות (כ־30 יחידות) — רשות, אך מומלצות בחום!</b></p>",
			"<p><b>לבצק הפריך:</b></p>",
			"<ul>",
			"<li>350 גרם קמח לבן (2.5 כוסות)</li>",
			"<li>100 גרם אבקת סוכר</li>",
			"<li>200 גרם חמאה קרה חתוכה לקוביות (או נטורינה/שמן קוקוס מוצק לגרסה פרווה)</li>",
			"<li>1 ביצה גדולה + 1 חלמון</li>",
			"<li>קליפה מגורדת מחצי לימון או תפוז</li>",
			"<li>1 כפית תמצית וניל וקורט מלח</li>",
			"<li>1–2 כפות מים קרים או מיץ תפוזים (במידת הצורך לאיחוד)</li>",
			"</ul>",
			"<p><b>רעיונות למלית:</b> מלית פרג מסורתית (פרג טחון טרי מבושל עם חלב/מים, דבש, סוכר וגרידת לימון), ריבת משמש סמיכה, ממרח תמרים ואגוזים, ריבת שזיפים (לקוואר) או שוקולד מריר.</p>",
			"<p><b>אופן ההכנה:</b></p>",
			"<ol>",
			"<li>מעבדים קמח, אבקת סוכר, מלח וחמאה קרה לפירורים עדינים (במעבד מזון או בידיים).</li>",
			"<li>מוסיפים ביצה, חלמון, וניל וגרידת הדרים ומאחדים בזריזות לכדור בצק אחיד. עוטפים ומצננים במקרר שעה לפחות.</li>",
			"<li>מרדדים על משטח מקומח לעובי של כ־4 מ״מ וקורצים עיגולים בקוטר 7–8 ס״מ.</li>",
			"<li>מניחים כפית גדושה של מלית במרכז כל עיגול, מברישים מעט מים בשוליים וצובטים היטב לשלוש פינות משולשות.</li>",
			"<li><b>סוד ההצלחה:</b> מכניסים את התבנית עם אוזני המן המעוצבות למקפיא או למקרר ל־20 דקות לפני האפייה — כך הן לא ייפתחו בתנור!</li>",
			"<li>אופים ב־180 מעלות צלזיוס כ־12–15 דקות עד הזהבה עדינה בשוליים. מצננים ומפדרים באבקת סוכר. חג פורים שמח!</li>",
			"</ol>",
		}, "")

		if scHe, err := sceneSvc.Create(ctx, recipeCh.ID, "מתכון אוזני המן (עברית — רשות!)"); err == nil {
			_, _ = sceneSvc.SaveActiveContent(ctx, scHe.ID, heRecipeHTML, model.StatusDone)
			lid := locPalace.ID
			_, _ = sceneSvc.UpdateActiveTags(ctx, scHe.ID, service.SceneTagsInput{
				LocationID: &lid,
				POVType:    "2nd",
				SceneTime:  "י״ד באדר — פורים",
				StrandIDs:  []int64{sReversal.ID},
			})
		}

		enRecipeHTML := strings.Join([]string{
			"<p><b>Classic Purim Hamantaschen (Makes ~30 cookies) — Strictly Optional!</b></p>",
			"<p><i>Hamantaschen (״Haman’s pockets״ or ״Haman’s ears״) are triangular filled pastries traditionally eaten on Purim. Completely optional — yet a delightful companion while exploring Megillat Esther.</i></p>",
			"<p><b>Tender Citrus-Vanilla Dough:</b></p>",
			"<ul>",
			"<li>350 g (2 ¾ cups) all-purpose flour</li>",
			"<li>100 g (¾ cup + 2 tbsp) icing / powdered sugar (or granulated sugar)</li>",
			"<li>200 g (14 tbsp) cold unsalted butter, cubed (or plant-based butter for pareve)</li>",
			"<li>1 large egg + 1 egg yolk</li>",
			"<li>Finely grated zest of ½ orange or lemon</li>",
			"<li>1 tsp pure vanilla extract and ¼ tsp fine salt</li>",
			"<li>1–2 tbsp cold water or orange juice, only if needed to bring the dough together</li>",
			"</ul>",
			"<p><b>Classic Fillings:</b> Traditional <i>mohn</i> (sweet poppy-seed paste simmered with honey &amp; lemon zest), <i>lekvar</i> (thick prune butter), apricot jam, date-walnut spread, or dark chocolate ganache.</p>",
			"<p><b>Method:</b></p>",
			"<ol>",
			"<li>Rub or pulse the flour, sugar, salt, and cold butter until it resembles coarse breadcrumbs.</li>",
			"<li>Mix in the egg, yolk, vanilla, and zest just until a smooth dough forms. Wrap and chill for at least 1 hour.</li>",
			"<li>Roll out on a lightly floured surface to 4 mm (⅛ inch) thick and cut 7–8 cm (3 inch) circles.</li>",
			"<li>Spoon 1 teaspoon of thick filling into the centre of each circle. Dab the rim lightly with water and pinch three sides firmly into a neat triangle, leaving a small peek of filling in the middle.</li>",
			"<li><b>Key Baker’s Trick:</b> Chill the shaped tray in the fridge or freezer for 20 minutes before baking so the pinched corners stay closed!</li>",
			"<li>Bake at 180°C (350°F) for 12–15 minutes until the edges turn lightly golden. Cool completely and dust with icing sugar. Chag Purim Sameach!</li>",
			"</ol>",
		}, "")

		if scEn, err := sceneSvc.Create(ctx, recipeCh.ID, "Hamantaschen Recipe (English — Optional!)"); err == nil {
			_, _ = sceneSvc.SaveActiveContent(ctx, scEn.ID, enRecipeHTML, model.StatusDone)
			lid := locPalace.ID
			_, _ = sceneSvc.UpdateActiveTags(ctx, scEn.ID, service.SceneTagsInput{
				LocationID: &lid,
				POVType:    "2nd",
				SceneTime:  "14 Adar — Purim",
				StrandIDs:  []int64{sReversal.ID},
			})
		}
	}

	return meta, nil
}
