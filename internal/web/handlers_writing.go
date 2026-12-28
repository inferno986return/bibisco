package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

// --- Architecture & Strands ---

func (s *Server) handleArchitectureList(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	items, _ := service.NewArchitectureService(s.mgr).List(ctx)
	strands, _ := service.NewStrandService(s.mgr).List(ctx)
	vd := s.buildViewData(ctx, "Architecture", "architecture", map[string]any{
		"Items":   items,
		"Strands": strands,
	})
	s.renderPage(w, r, "architecture", vd)
}

func (s *Server) handleArchitectureEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	archType := r.PathValue("type")
	item, err := service.NewArchitectureService(s.mgr).Get(ctx, archType)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, capitalizeFirst(archType), "architecture", map[string]any{
		"Item":    item,
		"SaveURL": "/architecture/" + archType,
		"BackURL": "/architecture",
	})
	s.renderPage(w, r, "architecture_edit", vd)
}

func (s *Server) handleArchitectureSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	archType := r.PathValue("type")
	item, err := service.NewArchitectureService(s.mgr).Save(ctx, archType, r.FormValue("html"), r.FormValue("status"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToast(w, s.savedToast(loc))
		s.renderPartial(w, "save_status", map[string]any{"Locale": loc, "Words": item.Words, "Characters": item.Characters, "Status": item.Status})
		return
	}
	http.Redirect(w, r, "/architecture/"+archType, http.StatusSeeOther)
}

func (s *Server) handleStrandCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	st, err := service.NewStrandService(s.mgr).Create(ctx, r.FormValue("name"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/strands/%d", st.ID), http.StatusSeeOther)
}

func (s *Server) handleStrandEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	st, err := service.NewStrandService(s.mgr).Get(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, st.Name, "architecture", map[string]any{
		"Strand": st,
	})
	s.renderPage(w, r, "strand_edit", vd)
}

func (s *Server) handleStrandSave(w http.ResponseWriter, r *http.Request) {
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
	st, err := service.NewStrandService(s.mgr).Update(ctx, id, r.FormValue("name"), r.FormValue("html"), r.FormValue("status"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToastAndTitle(w, s.savedToast(loc), st.Name)
		s.renderPartial(w, "save_status", map[string]any{
			"Locale":         loc,
			"Words":          st.Words,
			"Characters":     st.Characters,
			"Status":         st.Status,
			"ProjectDir":     s.currentProjectDir(ctx),
			"OOBHeadingID":   "strand-heading",
			"OOBHeadingText": st.Name,
		})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/strands/%d", id), http.StatusSeeOther)
}

func (s *Server) handleStrandDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	id, err := parseInt64Param(r, "id")
	if err == nil {
		_ = service.NewStrandService(s.mgr).Delete(r.Context(), id)
	}
	http.Redirect(w, r, "/architecture", http.StatusSeeOther)
}

func (s *Server) handleStrandReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ids, err := parseIDList(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = service.NewStrandService(s.mgr).Reorder(r.Context(), ids)
	w.WriteHeader(http.StatusNoContent)
}

// --- Sections (Parts / Acts / Books) ---

func (s *Server) handleSectionsList(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	sections, _ := service.NewSectionService(s.mgr).List(ctx, true)
	chapters, _ := service.NewChapterService(s.mgr).List(ctx, false)
	var unassigned []model.Chapter
	for _, ch := range chapters {
		if ch.SectionID == nil {
			unassigned = append(unassigned, ch)
		}
	}
	vd := s.buildViewData(ctx, "Sections", "sections", map[string]any{
		"Sections":   sections,
		"Unassigned": unassigned,
		"AllChapters": chapters,
	})
	s.renderPage(w, r, "sections", vd)
}

func (s *Server) handleSectionCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	_, err := service.NewSectionService(s.mgr).Create(ctx, r.FormValue("title"), r.FormValue("subtitle"), r.FormValue("description"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/sections", http.StatusSeeOther)
}

func (s *Server) handleSectionUpdate(w http.ResponseWriter, r *http.Request) {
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
	_, _ = service.NewSectionService(s.mgr).Update(ctx, id, r.FormValue("title"), r.FormValue("subtitle"), r.FormValue("description"))
	http.Redirect(w, r, "/sections", http.StatusSeeOther)
}

func (s *Server) handleSectionDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	id, err := parseInt64Param(r, "id")
	if err == nil {
		_ = service.NewSectionService(s.mgr).Delete(r.Context(), id)
	}
	http.Redirect(w, r, "/sections", http.StatusSeeOther)
}

func (s *Server) handleSectionReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ids, err := parseIDList(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = service.NewSectionService(s.mgr).Reorder(r.Context(), ids)
	w.WriteHeader(http.StatusNoContent)
}

// --- Chapters & Scenes ---

func (s *Server) handleChaptersList(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	chapters, _ := service.NewChapterService(s.mgr).List(ctx, true)
	sections, _ := service.NewSectionService(s.mgr).List(ctx, false)
	totalWords := 0
	for _, c := range chapters {
		totalWords += c.Words
	}
	vd := s.buildViewData(ctx, "Chapters", "chapters", map[string]any{
		"Chapters":   chapters,
		"Sections":   sections,
		"TotalWords": totalWords,
	})
	s.renderPage(w, r, "chapters", vd)
}

func (s *Server) handleChapterCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	var secID *int64
	if raw := strings.TrimSpace(r.FormValue("section_id")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			secID = &parsed
		}
	}
	ch, err := service.NewChapterService(s.mgr).CreateWithSection(ctx, r.FormValue("title"), secID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d", ch.ID), http.StatusSeeOther)
}

func (s *Server) handleChapterSetSection(w http.ResponseWriter, r *http.Request) {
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
	var secID *int64
	if raw := strings.TrimSpace(r.FormValue("section_id")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			secID = &parsed
		}
	}
	_, _ = service.NewChapterService(s.mgr).SetSection(ctx, id, secID)
	redirect := r.FormValue("redirect")
	if redirect == "sections" {
		http.Redirect(w, r, "/sections", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d", id), http.StatusSeeOther)
}

func (s *Server) handleChapterReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ids, err := parseIDList(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = service.NewChapterService(s.mgr).Reorder(r.Context(), ids)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleChapterDetail(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ch, err := service.NewChapterService(s.mgr).Get(ctx, id, true)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sections, _ := service.NewSectionService(s.mgr).List(ctx, false)
	vd := s.buildViewData(ctx, ch.Title, "chapters", map[string]any{
		"Chapter":  ch,
		"Sections": sections,
	})
	s.renderPage(w, r, "chapter_detail", vd)
}

func (s *Server) handleChapterRename(w http.ResponseWriter, r *http.Request) {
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
	_, _ = service.NewChapterService(s.mgr).Rename(ctx, id, r.FormValue("title"))
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d", id), http.StatusSeeOther)
}

func (s *Server) handleChapterDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	id, err := parseInt64Param(r, "id")
	if err == nil {
		_ = service.NewChapterService(s.mgr).Delete(r.Context(), id)
	}
	http.Redirect(w, r, "/chapters", http.StatusSeeOther)
}

func (s *Server) handleChapterReasonEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ch, err := service.NewChapterService(s.mgr).Get(ctx, id, false)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, ch.Title+" — Reason", "chapters", map[string]any{
		"Chapter":   ch,
		"Mode":      "reason",
		"HTML":      ch.ReasonHTML,
		"Status":    ch.ReasonStatus,
		"Words":     ch.ReasonWords,
		"Chars":     ch.ReasonCharacters,
		"SaveURL":   fmt.Sprintf("/chapters/%d/reason", ch.ID),
		"BackURL":   fmt.Sprintf("/chapters/%d", ch.ID),
		"HasStatus": true,
	})
	s.renderPage(w, r, "chapter_info_edit", vd)
}

func (s *Server) handleChapterReasonSave(w http.ResponseWriter, r *http.Request) {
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
	ch, err := service.NewChapterService(s.mgr).SaveReason(ctx, id, r.FormValue("html"), r.FormValue("status"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToast(w, s.savedToast(loc))
		s.renderPartial(w, "save_status", map[string]any{"Locale": loc, "Words": ch.ReasonWords, "Characters": ch.ReasonCharacters, "Status": ch.ReasonStatus})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/reason", id), http.StatusSeeOther)
}

func (s *Server) handleChapterNotesEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	id, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ch, err := service.NewChapterService(s.mgr).Get(ctx, id, false)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, ch.Title+" — Notes", "chapters", map[string]any{
		"Chapter":   ch,
		"Mode":      "notes",
		"HTML":      ch.NotesHTML,
		"Status":    "",
		"Words":     ch.NotesWords,
		"Chars":     ch.NotesCharacters,
		"SaveURL":   fmt.Sprintf("/chapters/%d/notes", ch.ID),
		"BackURL":   fmt.Sprintf("/chapters/%d", ch.ID),
		"HasStatus": false,
	})
	s.renderPage(w, r, "chapter_info_edit", vd)
}

func (s *Server) handleChapterNotesSave(w http.ResponseWriter, r *http.Request) {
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
	ch, err := service.NewChapterService(s.mgr).SaveNotes(ctx, id, r.FormValue("html"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToast(w, s.savedToast(loc))
		s.renderPartial(w, "save_status", map[string]any{"Locale": loc, "Words": ch.NotesWords, "Characters": ch.NotesCharacters, "Status": ""})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/notes", id), http.StatusSeeOther)
}

func (s *Server) handleSceneCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	chapterID, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sc, err := service.NewSceneService(s.mgr).Create(ctx, chapterID, r.FormValue("title"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/scenes/%d", chapterID, sc.ID), http.StatusSeeOther)
}

func (s *Server) handleSceneReorder(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	chapterID, err := parseInt64Param(r, "id")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ids, err := parseIDList(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = service.NewSceneService(s.mgr).Reorder(r.Context(), chapterID, ids)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSceneEdit(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	chapterID, err1 := parseInt64Param(r, "chapterId")
	sceneID, err2 := parseInt64Param(r, "sceneId")
	if err1 != nil || err2 != nil {
		http.NotFound(w, r)
		return
	}
	ch, err := service.NewChapterService(s.mgr).Get(ctx, chapterID, false)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sc, err := service.NewSceneService(s.mgr).Get(ctx, sceneID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	vd := s.buildViewData(ctx, sc.Title, "chapters", map[string]any{
		"Chapter": ch,
		"Scene":   sc,
	})
	s.renderPage(w, r, "scene_edit", vd)
}

func (s *Server) handleSceneSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	chapterID, _ := parseInt64Param(r, "chapterId")
	sceneID, err := parseInt64Param(r, "sceneId")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sc, err := service.NewSceneService(s.mgr).SaveActiveContent(ctx, sceneID, r.FormValue("html"), r.FormValue("status"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		loc := s.currentLocale(r)
		s.triggerToast(w, s.savedToast(loc))
		s.renderPartial(w, "save_status", map[string]any{"Locale": loc, "Words": sc.Words, "Characters": sc.Characters, "Status": sc.Status})
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/scenes/%d", chapterID, sceneID), http.StatusSeeOther)
}

func (s *Server) handleSceneRename(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	chapterID, _ := parseInt64Param(r, "chapterId")
	sceneID, _ := parseInt64Param(r, "sceneId")
	_, _ = service.NewSceneService(s.mgr).Rename(ctx, sceneID, r.FormValue("title"))
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/scenes/%d", chapterID, sceneID), http.StatusSeeOther)
}

func (s *Server) handleSceneDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	chapterID, _ := parseInt64Param(r, "chapterId")
	sceneID, _ := parseInt64Param(r, "sceneId")
	_ = service.NewSceneService(s.mgr).Delete(r.Context(), sceneID)
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d", chapterID), http.StatusSeeOther)
}

func (s *Server) handleSceneRevisionCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	chapterID, _ := parseInt64Param(r, "chapterId")
	sceneID, _ := parseInt64Param(r, "sceneId")
	_, _ = service.NewSceneService(s.mgr).CreateRevision(r.Context(), sceneID)
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/scenes/%d", chapterID, sceneID), http.StatusSeeOther)
}

func (s *Server) handleSceneRevisionSwitch(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	_ = r.ParseForm()
	chapterID, _ := parseInt64Param(r, "chapterId")
	sceneID, _ := parseInt64Param(r, "sceneId")
	revNo, _ := strconv.Atoi(r.FormValue("revision_no"))
	if revNo > 0 {
		_, _ = service.NewSceneService(s.mgr).SwitchRevision(r.Context(), sceneID, revNo)
	}
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/scenes/%d", chapterID, sceneID), http.StatusSeeOther)
}

func (s *Server) handleSceneRevisionDelete(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	chapterID, _ := parseInt64Param(r, "chapterId")
	sceneID, _ := parseInt64Param(r, "sceneId")
	_, _ = service.NewSceneService(s.mgr).DeleteActiveRevision(r.Context(), sceneID)
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/scenes/%d", chapterID, sceneID), http.StatusSeeOther)
}

func (s *Server) handleSceneTagsPage(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	chapterID, err1 := parseInt64Param(r, "chapterId")
	sceneID, err2 := parseInt64Param(r, "sceneId")
	if err1 != nil || err2 != nil {
		http.NotFound(w, r)
		return
	}
	ch, _ := service.NewChapterService(s.mgr).Get(ctx, chapterID, false)
	sc, err := service.NewSceneService(s.mgr).Get(ctx, sceneID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	charSvc := service.NewCharacterService(s.mgr)
	mainChars, _ := charSvc.ListMain(ctx)
	secChars, _ := charSvc.ListSecondary(ctx)
	locs, _ := service.NewLocationService(s.mgr).List(ctx)
	strands, _ := service.NewStrandService(s.mgr).List(ctx)

	vd := s.buildViewData(ctx, sc.Title+" — Tags", "chapters", map[string]any{
		"Chapter":        ch,
		"Scene":          sc,
		"MainCharacters": mainChars,
		"SecCharacters":  secChars,
		"Locations":      locs,
		"Strands":        strands,
		"POVTypes":       model.POVTypes,
	})
	s.renderPage(w, r, "scene_tags", vd)
}

func (s *Server) handleSceneTagsSave(w http.ResponseWriter, r *http.Request) {
	if !s.requireProject(w, r) {
		return
	}
	ctx := r.Context()
	_ = r.ParseForm()
	chapterID, _ := parseInt64Param(r, "chapterId")
	sceneID, _ := parseInt64Param(r, "sceneId")

	var in service.SceneTagsInput
	if locStr := r.FormValue("location_id"); locStr != "" {
		if id, err := strconv.ParseInt(locStr, 10, 64); err == nil && id > 0 {
			in.LocationID = &id
		}
	}
	in.POVType = r.FormValue("pov_type")
	if povChar := r.FormValue("pov_character"); povChar != "" {
		parts := strings.SplitN(povChar, ":", 2)
		if len(parts) == 2 {
			if id, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
				in.POVCharacterKind = parts[0]
				in.POVCharacterID = &id
			}
		}
	}
	in.TimeGregorian = r.FormValue("time_gregorian") != "0"
	in.SceneTime = r.FormValue("scene_time")

	for _, cv := range r.Form["characters"] {
		parts := strings.SplitN(cv, ":", 2)
		if len(parts) == 2 {
			if id, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
				in.CharacterRefs = append(in.CharacterRefs, model.CharacterRef{Kind: parts[0], ID: id})
			}
		}
	}
	for _, sv := range r.Form["strands"] {
		if id, err := strconv.ParseInt(sv, 10, 64); err == nil {
			in.StrandIDs = append(in.StrandIDs, id)
		}
	}

	_, _ = service.NewSceneService(s.mgr).UpdateActiveTags(ctx, sceneID, in)
	http.Redirect(w, r, fmt.Sprintf("/chapters/%d/scenes/%d", chapterID, sceneID), http.StatusSeeOther)
}
