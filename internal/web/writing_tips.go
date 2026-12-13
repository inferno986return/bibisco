package web

import (
	"net/http"

	"bibisgo/internal/service"
)

func (s *Server) handleWritingTipsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	loc := s.currentLocale(r)

	activeWords := 80000
	if s.mgr.ActiveProjectID() != "" {
		if summary, err := service.NewProjectService(s.mgr).GetSummary(ctx); err == nil && summary.TotalWords > 10000 {
			activeWords = summary.TotalWords
		}
	}

	title := "Writer’s Encyclopaedia"
	if s.i18n != nil {
		title = s.i18n.T(loc, "ui.tips.title")
	}

	vd := s.buildViewData(ctx, title, "writing-tips", map[string]any{
		"DefaultTargetWords": activeWords,
	})
	s.renderPage(w, r, "writing_tips", vd)
}
