package web

import (
	"fmt"
	"html"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"bibisgo/internal/i18n"
	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

// --- Characters ---

func (s *Server) handleCharactersList(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	charSvc := service.NewCharacterService(s.mgr)
	mainChars, _ := charSvc.ListMain(ctx)
	secChars, _ := charSvc.ListSecondary(ctx)

	vd := s.buildViewData(ctx, "Characters", "characters", map[string]any{
		"MainCharacters": mainChars,
		"SecCharacters":  secChars,
	})
	s.renderPage(w, r, "characters", vd)
}

func (s *Server) handleMainCharCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	mc, err := service.NewCharacterService(s.mgr).CreateMain(r.Context(), r.FormValue("name"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/characters/main/%d", mc.ID), http.StatusSeeOther)
}

func (s *Server) handleMainCharReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	if ids, err := parseIDList(r); err == nil {
		_ = service.NewCharacterService(s.mgr).ReorderMain(r.Context(), ids)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMainCharDetail(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	mc, err := service.NewCharacterService(s.mgr).GetMain(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, mc.Name, "characters", map[string]any{
		"Character": mc,
	})
	s.renderPage(w, r, "main_character_detail", vd)
}

func (s *Server) handleMainCharRename(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	_, _ = service.NewCharacterService(s.mgr).RenameMain(r.Context(), id, r.FormValue("name"))
	http.Redirect(w, r, fmt.Sprintf("/characters/main/%d", id), http.StatusSeeOther)
}

func (s *Server) handleMainCharDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	id, _ := parseInt64Param(r, "id")
	_ = service.NewCharacterService(s.mgr).DeleteMain(r.Context(), id)
	http.Redirect(w, r, "/characters", http.StatusSeeOther)
}

func (s *Server) handleMainCharInterviewPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sectionKey := r.PathValue("section")
	mc, err := service.NewCharacterService(s.mgr).GetMain(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var activeSec *model.InterviewSection
	for i := range mc.Sections {
		if mc.Sections[i].SectionKey == sectionKey {
			sec := mc.Sections[i]
			activeSec = &sec
			break
		}
	}
	if activeSec == nil {
		http.NotFound(w, r)
		return
	}

	qIdx, _ := strconv.Atoi(r.URL.Query().Get("q"))
	if qIdx < 0 || qIdx >= len(activeSec.Answers) {
		qIdx = 0
	}
	var currentAnswer model.InterviewAnswer
	if len(activeSec.Answers) > 0 {
		currentAnswer = activeSec.Answers[qIdx]
	}

	vd := s.buildViewData(ctx, mc.Name+" — "+sectionKey, "characters", map[string]any{
		"Character":     mc,
		"Section":       activeSec,
		"QuestionIndex": qIdx,
		"QuestionCount": len(activeSec.Answers),
		"CurrentAnswer": currentAnswer,
	})
	s.renderPage(w, r, "character_interview", vd)
}

func (s *Server) handleMainCharInterviewAnswerSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	sectionKey := r.PathValue("section")
	qIdx, _ := strconv.Atoi(r.FormValue("question_index"))
	status := r.FormValue("status")

	if err := service.NewCharacterService(s.mgr).SaveMainInterviewAnswer(ctx, id, sectionKey, qIdx, r.FormValue("html"), status); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToast(w, s.savedToast(loc))
		mc, _ := service.NewCharacterService(s.mgr).GetMain(ctx, id)
		words, chars := 0, 0
		if mc != nil {
			words, chars = mc.Words, mc.Characters
		}
		s.renderPartial(w, "save_status", map[string]any{"Locale": loc, "Words": words, "Characters": chars, "Status": status})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/characters/main/%d/interview/%s?q=%d", id, sectionKey, qIdx), http.StatusSeeOther)
}

func (s *Server) handleMainCharInterviewFreeTextSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	sectionKey := r.PathValue("section")
	status := r.FormValue("status")

	if err := service.NewCharacterService(s.mgr).SaveMainInterviewFreeText(ctx, id, sectionKey, true, r.FormValue("html"), status); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToast(w, s.savedToast(loc))
		mc, _ := service.NewCharacterService(s.mgr).GetMain(ctx, id)
		words, chars := 0, 0
		if mc != nil {
			words, chars = mc.Words, mc.Characters
		}
		s.renderPartial(w, "save_status", map[string]any{"Locale": loc, "Words": words, "Characters": chars, "Status": status})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/characters/main/%d/interview/%s", id, sectionKey), http.StatusSeeOther)
}

func (s *Server) handleMainCharInterviewToggle(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	sectionKey := r.PathValue("section")
	enable := r.FormValue("freetext") == "1"
	_ = service.NewCharacterService(s.mgr).ToggleMainInterviewMode(r.Context(), id, sectionKey, enable)
	http.Redirect(w, r, fmt.Sprintf("/characters/main/%d/interview/%s", id, sectionKey), http.StatusSeeOther)
}

func (s *Server) handleMainCharNarrativePage(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sec := r.PathValue("section")
	mc, err := service.NewCharacterService(s.mgr).GetMain(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var htmlStr, status string
	var words, chars int
	switch sec {
	case "lifebeforestorybeginning":
		htmlStr, status, words, chars = mc.LifeBeforeHTML, mc.LifeBeforeStatus, mc.LifeBeforeWords, mc.LifeBeforeChars
	case "conflict":
		htmlStr, status, words, chars = mc.ConflictHTML, mc.ConflictStatus, mc.ConflictWords, mc.ConflictChars
	case "evolutionduringthestory":
		htmlStr, status, words, chars = mc.EvolutionHTML, mc.EvolutionStatus, mc.EvolutionWords, mc.EvolutionChars
	default:
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, mc.Name+" — "+sec, "characters", map[string]any{
		"Character": mc,
		"Section":   sec,
		"HTML":      htmlStr,
		"Status":    status,
		"Words":     words,
		"Chars":     chars,
		"SaveURL":   fmt.Sprintf("/characters/main/%d/section/%s", mc.ID, sec),
		"BackURL":   fmt.Sprintf("/characters/main/%d", mc.ID),
	})
	s.renderPage(w, r, "character_section_edit", vd)
}

func (s *Server) handleMainCharNarrativeSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	sec := r.PathValue("section")
	mc, err := service.NewCharacterService(s.mgr).SaveMainNarrativeSection(ctx, id, sec, r.FormValue("html"), r.FormValue("status"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToast(w, s.savedToast(loc))
		s.renderPartial(w, "save_status", map[string]any{"Locale": loc, "Words": mc.Words, "Characters": mc.Characters, "Status": r.FormValue("status")})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/characters/main/%d/section/%s", id, sec), http.StatusSeeOther)
}

func (s *Server) handleMainCharOceanSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	parseScore := func(key string) int {
		v, err := strconv.Atoi(strings.TrimSpace(r.FormValue(key)))
		if err != nil {
			return 50
		}
		return v
	}
	profile := model.OceanProfile{
		Openness:              parseScore("openness"),
		Conscientiousness:     parseScore("conscientiousness"),
		Extraversion:          parseScore("extraversion"),
		Agreeableness:         parseScore("agreeableness"),
		Neuroticism:           parseScore("neuroticism"),
		OpennessNote:          r.FormValue("openness_note"),
		ConscientiousnessNote: r.FormValue("conscientiousness_note"),
		ExtraversionNote:      r.FormValue("extraversion_note"),
		AgreeablenessNote:     r.FormValue("agreeableness_note"),
		NeuroticismNote:       r.FormValue("neuroticism_note"),
	}
	if _, err := service.NewCharacterService(s.mgr).SaveMainOcean(ctx, id, profile); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		msg := s.i18n.T(loc, "ui.ocean.saved")
		s.triggerToast(w, msg)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<span class="badge badge-done">✓ %s</span>`, msg)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/characters/main/%d/interview/psychology", id), http.StatusSeeOther)
}

func (s *Server) handleSecCharCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	sc, err := service.NewCharacterService(s.mgr).CreateSecondary(r.Context(), r.FormValue("name"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/characters/secondary/%d", sc.ID), http.StatusSeeOther)
}

func (s *Server) handleSecCharReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	if ids, err := parseIDList(r); err == nil {
		_ = service.NewCharacterService(s.mgr).ReorderSecondary(r.Context(), ids)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSecCharEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sc, err := service.NewCharacterService(s.mgr).GetSecondary(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, sc.Name, "characters", map[string]any{
		"Character": sc,
	})
	s.renderPage(w, r, "secondary_character_edit", vd)
}

func (s *Server) handleSecCharSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	sc, err := service.NewCharacterService(s.mgr).UpdateSecondary(ctx, id, r.FormValue("name"), r.FormValue("html"), r.FormValue("status"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToastAndTitle(w, s.savedToast(loc), sc.Name)
		s.renderPartial(w, "save_status", map[string]any{
			"Locale":         loc,
			"Words":          sc.Words,
			"Characters":     sc.Characters,
			"Status":         sc.Status,
			"ProjectDir":     s.currentProjectDir(ctx),
			"OOBHeadingID":   "sec-char-heading",
			"OOBHeadingText": sc.Name,
		})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/characters/secondary/%d", id), http.StatusSeeOther)
}

func (s *Server) handleSecCharDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	id, _ := parseInt64Param(r, "id")
	_ = service.NewCharacterService(s.mgr).DeleteSecondary(r.Context(), id)
	http.Redirect(w, r, "/characters", http.StatusSeeOther)
}

// --- Locations ---

func (s *Server) handleLocationsList(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	locSvc := service.NewLocationService(s.mgr)
	locs, _ := locSvc.List(ctx)
	tree := service.BuildLocationTree(locs)
	nations, states, cities, _ := locSvc.DistinctGeoValues(ctx)

	vd := s.buildViewData(ctx, "Locations", "locations", map[string]any{
		"Locations":    locs,
		"LocationTree": tree,
		"Nations":      nations,
		"States":       states,
		"Cities":       cities,
	})
	s.renderPage(w, r, "locations", vd)
}

func (s *Server) handleLocationCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	var parentID *int64
	if rawParent := strings.TrimSpace(r.FormValue("parent_id")); rawParent != "" {
		if pid, err := strconv.ParseInt(rawParent, 10, 64); err == nil && pid > 0 {
			parentID = &pid
		}
	}
	loc, err := service.NewLocationService(s.mgr).CreateWithParent(r.Context(),
		parentID,
		r.FormValue("location"), r.FormValue("nation"), r.FormValue("state"), r.FormValue("city"),
		r.FormValue("building_purpose"), r.FormValue("setting_type"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/locations/%d", loc.ID), http.StatusSeeOther)
}

func (s *Server) handleLocationReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	if ids, err := parseIDList(r); err == nil {
		_ = service.NewLocationService(s.mgr).Reorder(r.Context(), ids)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleLocationEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	locSvc := service.NewLocationService(s.mgr)
	loc, err := locSvc.Get(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ancestors, _ := locSvc.Ancestors(ctx, id)
	candidates, _ := locSvc.ValidParentCandidates(ctx, id)
	nations, states, cities, _ := locSvc.DistinctGeoValues(ctx)
	vd := s.buildViewData(ctx, loc.FullName(), "locations", map[string]any{
		"Location":         loc,
		"Ancestors":        ancestors,
		"ParentCandidates": candidates,
		"Nations":          nations,
		"States":           states,
		"Cities":           cities,
	})
	s.renderPage(w, r, "location_edit", vd)
}

func (s *Server) handleLocationSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	var parentID *int64
	if rawParent := strings.TrimSpace(r.FormValue("parent_id")); rawParent != "" {
		if pid, err := strconv.ParseInt(rawParent, 10, 64); err == nil && pid > 0 {
			parentID = &pid
		}
	}
	loc, err := service.NewLocationService(s.mgr).UpdateDetails(ctx, id, service.LocationUpdateInput{
		ParentID:        parentID,
		Location:        r.FormValue("location"),
		Nation:          r.FormValue("nation"),
		State:           r.FormValue("state"),
		City:            r.FormValue("city"),
		Address:         r.FormValue("address"),
		PostalCode:      r.FormValue("postal_code"),
		Phone:           r.FormValue("phone"),
		Coordinates:     r.FormValue("coordinates"),
		What3Words:      r.FormValue("what3words"),
		BuildingPurpose: r.FormValue("building_purpose"),
		SettingType:     r.FormValue("setting_type"),
		HTML:            r.FormValue("html"),
		Status:          r.FormValue("status"),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		uiLoc := s.currentLocale(r)
		nations, states, cities, _ := service.NewLocationService(s.mgr).DistinctGeoValues(ctx)
		s.triggerToastAndTitle(w, s.savedToast(uiLoc), loc.FullName())
		s.renderPartial(w, "save_status", map[string]any{
			"Locale":         uiLoc,
			"Words":          loc.Words,
			"Characters":     loc.Characters,
			"Status":         loc.Status,
			"ProjectDir":     s.currentProjectDir(ctx),
			"OOBHeadingID":   "location-heading",
			"OOBHeadingText": loc.FullName(),
			"OOBGeoLists":    true,
			"Nations":        nations,
			"States":         states,
			"Cities":         cities,
		})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/locations/%d", id), http.StatusSeeOther)
}

func (s *Server) handleLocationDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	id, _ := parseInt64Param(r, "id")
	_ = service.NewLocationService(s.mgr).Delete(r.Context(), id)
	http.Redirect(w, r, "/locations", http.StatusSeeOther)
}

// --- Food & Drink ---

func (s *Server) handleFoodsList(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	foods, _ := service.NewFoodService(s.mgr).List(ctx)
	vd := s.buildViewData(ctx, "Food & Drink", "foods", map[string]any{
		"Foods": foods,
	})
	s.renderPage(w, r, "foods", vd)
}

func (s *Server) handleFoodCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	f, err := service.NewFoodService(s.mgr).Create(r.Context(),
		r.FormValue("name"), r.FormValue("category"), r.FormValue("origin"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/foods/%d", f.ID), http.StatusSeeOther)
}

func (s *Server) handleFoodReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	if ids, err := parseIDList(r); err == nil {
		_ = service.NewFoodService(s.mgr).Reorder(r.Context(), ids)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleFoodEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := service.NewFoodService(s.mgr).Get(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, f.Name, "foods", map[string]any{
		"Food": f,
	})
	s.renderPage(w, r, "food_edit", vd)
}

func (s *Server) handleFoodSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	id, _ := parseInt64Param(r, "id")
	f, err := service.NewFoodService(s.mgr).Update(ctx, id, service.FoodInput{
		Name:              r.FormValue("name"),
		Category:          r.FormValue("category"),
		Origin:            r.FormValue("origin"),
		SensoryNotes:      r.FormValue("sensory_notes"),
		StorySignificance: r.FormValue("story_significance"),
		RecipeNotes:       r.FormValue("recipe_notes"),
		HTML:              r.FormValue("html"),
		Status:            r.FormValue("status"),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		uiLoc := s.currentLocale(r)
		s.triggerToastAndTitle(w, s.savedToast(uiLoc), f.Name)
		s.renderPartial(w, "save_status", map[string]any{
			"Locale":         uiLoc,
			"Words":          f.Words,
			"Characters":     f.Characters,
			"Status":         f.Status,
			"ProjectDir":     s.currentProjectDir(ctx),
			"OOBHeadingID":   "food-heading",
			"OOBHeadingText": f.Name,
		})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/foods/%d", id), http.StatusSeeOther)
}

func (s *Server) handleFoodDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	id, _ := parseInt64Param(r, "id")
	_ = service.NewFoodService(s.mgr).Delete(r.Context(), id)
	http.Redirect(w, r, "/foods", http.StatusSeeOther)
}

// --- Media Streaming & Entity Image Galleries ---

func (s *Server) handleServeProjectImage(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("projectId")
	filename := r.PathValue("filename")
	fullPath, err := service.NewImageService(s.mgr).ResolveImagePath(projectID, filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, fullPath)
}

func (s *Server) handleEntityImagesPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	entityType := r.PathValue("entityType")
	entityID, err := parseInt64Param(r, "entityId")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	imgs, _ := service.NewImageService(s.mgr).ListImages(ctx, entityType, entityID)

	title, profileImg, backURL, nav := "Images", "", "/project", "characters"
	switch entityType {
	case "main_character":
		if mc, err := service.NewCharacterService(s.mgr).GetMain(ctx, entityID); err == nil {
			title, profileImg = mc.Name, mc.ProfileImage
		}
		backURL = fmt.Sprintf("/characters/main/%d", entityID)
	case "secondary_character":
		if sc, err := service.NewCharacterService(s.mgr).GetSecondary(ctx, entityID); err == nil {
			title, profileImg = sc.Name, sc.ProfileImage
		}
		backURL = fmt.Sprintf("/characters/secondary/%d", entityID)
	case "location":
		nav = "locations"
		if loc, err := service.NewLocationService(s.mgr).Get(ctx, entityID); err == nil {
			title, profileImg = loc.FullName(), loc.ProfileImage
		}
		backURL = fmt.Sprintf("/locations/%d", entityID)
	}

	vd := s.buildViewData(ctx, title+" — Images", nav, map[string]any{
		"EntityType":   entityType,
		"EntityID":     entityID,
		"EntityTitle":  title,
		"ProfileImage": profileImg,
		"Images":       imgs,
		"BackURL":      backURL,
	})
	s.renderPage(w, r, "entity_images", vd)
}

func (s *Server) handleEntityImageAdd(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	entityType := r.PathValue("entityType")
	entityID, err := parseInt64Param(r, "entityId")
	if err != nil {
		http.NotFound(w, r)
		return
	}

	imgSvc := service.NewImageService(s.mgr)
	// Support either multipart file upload OR local OS path chosen via native Wails dialog
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		_ = r.ParseMultipartForm(20 << 20)
		name := r.FormValue("name")
		asProfile := r.FormValue("set_profile") == "on"
		file, hdr, ferr := r.FormFile("file")
		if ferr == nil {
			defer file.Close()
			if name == "" {
				name = strings.TrimSuffix(hdr.Filename, filepath.Ext(hdr.Filename))
			}
			_, _ = imgSvc.AddImageFromReader(ctx, entityType, entityID, name, filepath.Ext(hdr.Filename), file, asProfile)
		} else if srcPath := strings.TrimSpace(r.FormValue("filepath")); srcPath != "" {
			if name == "" {
				name = strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
			}
			_, _ = imgSvc.AddImageFromFile(ctx, entityType, entityID, name, srcPath, asProfile)
		}
	} else {
		_ = r.ParseForm()
		srcPath := strings.TrimSpace(r.FormValue("filepath"))
		name := r.FormValue("name")
		asProfile := r.FormValue("set_profile") == "on"
		if srcPath != "" {
			if name == "" {
				name = strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
			}
			_, _ = imgSvc.AddImageFromFile(ctx, entityType, entityID, name, srcPath, asProfile)
		}
	}
	http.Redirect(w, r, fmt.Sprintf("/images/%s/%d", entityType, entityID), http.StatusSeeOther)
}

func (s *Server) handleEntityImageSetProfile(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	entityType := r.PathValue("entityType")
	entityID, _ := parseInt64Param(r, "entityId")
	_ = service.NewImageService(s.mgr).SetProfileImage(r.Context(), entityType, entityID, r.FormValue("filename"))
	http.Redirect(w, r, fmt.Sprintf("/images/%s/%d", entityType, entityID), http.StatusSeeOther)
}

func (s *Server) handleEntityImageDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	entityType := r.PathValue("entityType")
	entityID, _ := parseInt64Param(r, "entityId")
	_ = service.NewImageService(s.mgr).DeleteImage(r.Context(), entityType, entityID, r.FormValue("filename"))
	http.Redirect(w, r, fmt.Sprintf("/images/%s/%d", entityType, entityID), http.StatusSeeOther)
}

// --- Project Explorer Split-Pane Drawer ---

func (s *Server) handleExplorerMenu(w http.ResponseWriter, r *http.Request) {
	if s.mgr.ActiveProjectID() == "" {
		http.Error(w, "no project", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	archItems, _ := service.NewArchitectureService(s.mgr).List(ctx)
	strands, _ := service.NewStrandService(s.mgr).List(ctx)
	chapters, _ := service.NewChapterService(s.mgr).List(ctx, true)
	charSvc := service.NewCharacterService(s.mgr)
	mainChars, _ := charSvc.ListMain(ctx)
	secChars, _ := charSvc.ListSecondary(ctx)
	locs, _ := service.NewLocationService(s.mgr).List(ctx)
	foods, _ := service.NewFoodService(s.mgr).List(ctx)

	s.renderPartial(w, "explorer_menu", map[string]any{
		"Locale":         s.currentLocale(r),
		"Architecture":   archItems,
		"Strands":        strands,
		"Chapters":       chapters,
		"MainCharacters": mainChars,
		"SecCharacters":  secChars,
		"Locations":      locs,
		"Foods":          foods,
	})
}

func (s *Server) handleExplorerItem(w http.ResponseWriter, r *http.Request) {
	if s.mgr.ActiveProjectID() == "" {
		http.Error(w, "no project", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	kind := r.PathValue("type")
	rawID := r.PathValue("id")
	id, _ := strconv.ParseInt(rawID, 10, 64)

	type explorerSection struct {
		Heading string
		HTML    string
	}
	var title string
	var sections []explorerSection

	switch kind {
	case "architecture":
		if it, err := service.NewArchitectureService(s.mgr).Get(ctx, rawID); err == nil {
			title = capitalizeFirst(it.Type)
			sections = append(sections, explorerSection{HTML: it.HTML})
		}
	case "strand":
		if st, err := service.NewStrandService(s.mgr).Get(ctx, id); err == nil {
			title = st.Name
			sections = append(sections, explorerSection{HTML: st.Description})
		}
	case "chapter":
		if ch, err := service.NewChapterService(s.mgr).Get(ctx, id, true); err == nil {
			title = fmt.Sprintf("Chapter %d: %s", ch.Position, ch.Title)
			if ch.ReasonHTML != "" {
				sections = append(sections, explorerSection{Heading: "Reason", HTML: ch.ReasonHTML})
			}
			if ch.NotesHTML != "" {
				sections = append(sections, explorerSection{Heading: "Notes", HTML: ch.NotesHTML})
			}
			sceneSvc := service.NewSceneService(s.mgr)
			for _, sc := range ch.Scenes {
				if full, err := sceneSvc.Get(ctx, sc.ID); err == nil && full.ActiveRevision != nil {
					sections = append(sections, explorerSection{Heading: sc.Title, HTML: full.ActiveRevision.HTML})
				}
			}
		}
	case "main_character":
		if mc, err := service.NewCharacterService(s.mgr).GetMain(ctx, id); err == nil {
			title = mc.Name
			if mc.Ocean.Configured {
				oceanHTML := fmt.Sprintf(
					"<p><b>O</b>penness: %d/100 %s<br><b>C</b>onscientiousness: %d/100 %s<br><b>E</b>xtraversion: %d/100 %s<br><b>A</b>greeableness: %d/100 %s<br><b>N</b>euroticism: %d/100 %s</p>",
					mc.Ocean.Openness, oceanNoteParen(mc.Ocean.OpennessNote),
					mc.Ocean.Conscientiousness, oceanNoteParen(mc.Ocean.ConscientiousnessNote),
					mc.Ocean.Extraversion, oceanNoteParen(mc.Ocean.ExtraversionNote),
					mc.Ocean.Agreeableness, oceanNoteParen(mc.Ocean.AgreeablenessNote),
					mc.Ocean.Neuroticism, oceanNoteParen(mc.Ocean.NeuroticismNote),
				)
				sections = append(sections, explorerSection{Heading: "OCEAN (Big Five)", HTML: oceanHTML})
			}
			if mc.LifeBeforeHTML != "" {
				sections = append(sections, explorerSection{Heading: "Life before story", HTML: mc.LifeBeforeHTML})
			}
			if mc.ConflictHTML != "" {
				sections = append(sections, explorerSection{Heading: "Conflict", HTML: mc.ConflictHTML})
			}
			if mc.EvolutionHTML != "" {
				sections = append(sections, explorerSection{Heading: "Evolution", HTML: mc.EvolutionHTML})
			}
			for _, sec := range mc.Sections {
				if sec.FreeTextEnabled && sec.FreeTextHTML != "" {
					sections = append(sections, explorerSection{Heading: sec.SectionKey, HTML: sec.FreeTextHTML})
				} else {
					var joined strings.Builder
					for _, a := range sec.Answers {
						if strings.TrimSpace(a.AnswerHTML) != "" {
							joined.WriteString(a.AnswerHTML)
						}
					}
					if joined.Len() > 0 {
						sections = append(sections, explorerSection{Heading: sec.SectionKey, HTML: joined.String()})
					}
				}
			}
		}
	case "secondary_character":
		if sc, err := service.NewCharacterService(s.mgr).GetSecondary(ctx, id); err == nil {
			title = sc.Name
			sections = append(sections, explorerSection{HTML: sc.Description})
		}
	case "location":
		if loc, err := service.NewLocationService(s.mgr).Get(ctx, id); err == nil {
			title = loc.FullName()
			var metaParts []string
			if loc.ParentName != "" {
				metaParts = append(metaParts, "<b>Parent:</b> "+html.EscapeString(loc.ParentName))
			}
			if loc.SettingType != "" {
				metaParts = append(metaParts, "<b>Type:</b> "+html.EscapeString(capitalizeFirst(loc.SettingType)))
			}
			if loc.BuildingPurpose != "" {
				metaParts = append(metaParts, "<b>Purpose:</b> "+html.EscapeString(loc.BuildingPurpose))
			}
			if loc.Address != "" || loc.PostalCode != "" {
				addr := strings.TrimSpace(strings.TrimSpace(loc.Address) + " " + strings.TrimSpace(loc.PostalCode))
				metaParts = append(metaParts, "<b>Address:</b> "+html.EscapeString(addr))
			}
			if loc.Phone != "" {
				metaParts = append(metaParts, "<b>Phone:</b> "+html.EscapeString(loc.Phone))
			}
			if u := loc.GoogleMapsURL(); u != "" {
				metaParts = append(metaParts, fmt.Sprintf(`<b>Coordinates:</b> <a href="%s" target="_blank" rel="noopener">🗺️ %s</a>`, html.EscapeString(u), html.EscapeString(loc.Coordinates)))
			}
			if u := loc.What3WordsURL(); u != "" {
				metaParts = append(metaParts, fmt.Sprintf(`<b>what3words:</b> <a href="%s" target="_blank" rel="noopener">///%s</a>`, html.EscapeString(u), html.EscapeString(loc.CleanWhat3Words())))
			}
			if len(metaParts) > 0 {
				sections = append(sections, explorerSection{Heading: "Details", HTML: "<p>" + strings.Join(metaParts, "<br>") + "</p>"})
			}
			if loc.Description != "" {
				sections = append(sections, explorerSection{Heading: "Description", HTML: loc.Description})
			}
			if len(loc.SubLocations) > 0 {
				var subs []string
				for _, sl := range loc.SubLocations {
					subs = append(subs, "<li>"+html.EscapeString(sl.Location)+"</li>")
				}
				sections = append(sections, explorerSection{Heading: "Sub-locations", HTML: "<ul>" + strings.Join(subs, "") + "</ul>"})
			}
		}
	case "food":
		if f, err := service.NewFoodService(s.mgr).Get(ctx, id); err == nil {
			title = f.Name
			var metaParts []string
			if f.Category != "" {
				metaParts = append(metaParts, "<b>Category:</b> "+html.EscapeString(f.Category))
			}
			if f.Origin != "" {
				metaParts = append(metaParts, "<b>Culture / Origin:</b> "+html.EscapeString(f.Origin))
			}
			if f.SensoryNotes != "" {
				metaParts = append(metaParts, "<b>Sensory:</b> "+html.EscapeString(f.SensoryNotes))
			}
			if f.StorySignificance != "" {
				metaParts = append(metaParts, "<b>Story Significance:</b> "+html.EscapeString(f.StorySignificance))
			}
			if len(metaParts) > 0 {
				sections = append(sections, explorerSection{Heading: "Details", HTML: "<p>" + strings.Join(metaParts, "<br>") + "</p>"})
			}
			if f.Description != "" {
				sections = append(sections, explorerSection{Heading: "Story Notes", HTML: f.Description})
			}
			if strings.TrimSpace(f.RecipeNotes) != "" {
				sections = append(sections, explorerSection{Heading: "Ingredients & Recipe", HTML: "<p>" + strings.ReplaceAll(html.EscapeString(f.RecipeNotes), "\n", "<br>") + "</p>"})
			}
		}
	}

	projDir := "ltr"
	if ps, err := s.mgr.ActiveProject(); err == nil {
		if meta, merr := ps.GetMeta(ctx); merr == nil {
			projDir = i18n.Direction(meta.Language)
		}
	}
	s.renderPartial(w, "explorer_detail", map[string]any{
		"Locale":     s.currentLocale(r),
		"ProjectDir": projDir,
		"Title":      title,
		"Sections":   sections,
	})
}

func oceanNoteParen(note string) string {
	note = strings.TrimSpace(note)
	if note == "" {
		return ""
	}
	return "— " + html.EscapeString(note)
}
