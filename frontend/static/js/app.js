// Bibis-go App Shell, Wails v2 Native Bridge, Drag-and-Drop & Keyboard Shortcuts
(function () {
  'use strict';

  // Toast helper (also triggered via HTMX HX-Trigger: showToast)
  function showToast(message) {
    const root = document.getElementById('toast-root');
    if (!root || !message) return;
    const el = document.createElement('div');
    el.className = 'toast';
    el.textContent = message;
    root.appendChild(el);
    setTimeout(() => el.remove(), 3000);
  }
  window.BibisgoToast = showToast;

  document.body.addEventListener('showToast', function (evt) {
    const msg = typeof evt.detail === 'string' ? evt.detail : (evt.detail && evt.detail.value) || '';
    showToast(msg);
  });

  document.body.addEventListener('updateTitle', function (evt) {
    const title = typeof evt.detail === 'string' ? evt.detail : (evt.detail && evt.detail.value) || '';
    if (title) document.title = title + ' — Bibis-go';
  });

  // Wails v2 native dialog helpers (graceful fallback when running headless in browser)
  window.BibisgoPickDirectory = async function (inputId) {
    const input = document.getElementById(inputId);
    if (!input) return;
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.SelectDirectory) {
      try {
        const dir = await window.go.main.App.SelectDirectory(input.value || '');
        if (dir) input.value = dir;
      } catch (e) {
        showToast('Directory picker error: ' + e);
      }
    } else {
      const manual = window.prompt('Enter directory path:', input.value || '');
      if (manual !== null) input.value = manual;
    }
  };

  window.BibisgoPickFile = async function (inputId, title, pattern) {
    const input = document.getElementById(inputId);
    if (!input) return;
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.SelectFile) {
      try {
        const f = await window.go.main.App.SelectFile(title || 'Select file', pattern || '*', '');
        if (f) input.value = f;
      } catch (e) {
        showToast('File picker error: ' + e);
      }
    } else {
      const manual = window.prompt('Enter file path:', input.value || '');
      if (manual !== null) input.value = manual;
    }
  };

  window.BibisgoReveal = async function (path) {
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.RevealInFolder) {
      try {
        await window.go.main.App.RevealInFolder(path);
      } catch (e) {
        showToast('Reveal error: ' + e);
      }
    } else {
      showToast('File saved at: ' + path);
    }
  };

  window.BibisgoOpenExternal = function (url) {
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.OpenExternal) {
      window.go.main.App.OpenExternal(url);
    } else {
      window.open(url, '_blank', 'noopener');
    }
  };

  window.BibisgoToggleFullscreen = function () {
    const entering = !document.body.classList.contains('editor-fullscreen');
    document.body.classList.toggle('editor-fullscreen', entering);
    if (window.go && window.go.main && window.go.main.App && window.go.main.App.SetFullscreen) {
      window.go.main.App.SetFullscreen(entering);
    }
  };

  // HTML5 Drag-and-Drop Reordering for [data-reorder-url] grids
  function initSortableGrids(root) {
    (root || document).querySelectorAll('[data-reorder-url]').forEach(function (grid) {
      if (grid.dataset.dndInit === '1') return;
      grid.dataset.dndInit = '1';
      let dragged = null;

      grid.querySelectorAll('[data-item-id]').forEach(function (card) {
        card.setAttribute('draggable', 'true');
        card.addEventListener('dragstart', function (e) {
          dragged = card;
          card.classList.add('dragging');
          e.dataTransfer.effectAllowed = 'move';
          e.dataTransfer.setData('text/plain', card.dataset.itemId);
        });
        card.addEventListener('dragend', function () {
          card.classList.remove('dragging');
          grid.querySelectorAll('.drag-over').forEach(el => el.classList.remove('drag-over'));
          dragged = null;
        });
        card.addEventListener('dragover', function (e) {
          e.preventDefault();
          if (dragged && dragged !== card) {
            card.classList.add('drag-over');
          }
        });
        card.addEventListener('dragleave', function () {
          card.classList.remove('drag-over');
        });
        card.addEventListener('drop', function (e) {
          e.preventDefault();
          card.classList.remove('drag-over');
          if (!dragged || dragged === card) return;
          const items = Array.from(grid.querySelectorAll('[data-item-id]'));
          const fromIdx = items.indexOf(dragged);
          const toIdx = items.indexOf(card);
          if (fromIdx < toIdx) {
            card.after(dragged);
          } else {
            card.before(dragged);
          }
          const orderedIds = Array.from(grid.querySelectorAll('[data-item-id]')).map(el => el.dataset.itemId);
          const body = new URLSearchParams();
          body.set('ids', orderedIds.join(','));
          fetch(grid.dataset.reorderUrl, {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: body.toString()
          }).then(() => showToast(document.body.dataset.orderUpdatedLabel || 'Order updated'));
        });
      });
    });
  }

  // Global keyboard shortcuts
  document.addEventListener('keydown', function (e) {
    const mod = e.ctrlKey || e.metaKey;
    if (mod && e.key.toLowerCase() === 's') {
      const saveBtn = document.querySelector('[data-editor-save-btn]');
      if (saveBtn) {
        e.preventDefault();
        saveBtn.click();
      }
    } else if (e.key === 'F11') {
      if (document.querySelector('[data-quill-editor]')) {
        e.preventDefault();
        window.BibisgoToggleFullscreen();
      }
    } else if (e.key === 'Escape') {
      if (document.body.classList.contains('editor-fullscreen')) {
        window.BibisgoToggleFullscreen();
      }
      const ctx = document.getElementById('editor-context-menu');
      if (ctx) ctx.classList.add('hidden');
    }
  });

  // Support Banner dismiss (persisted in localStorage; links always remain in Info & Sidebar)
  function initSupportBanner() {
    const banner = document.getElementById('support-banner');
    const dismissBtn = document.getElementById('support-banner-dismiss');
    if (!banner) return;
    try {
      if (localStorage.getItem('bibisgo_support_banner_dismissed') === '1') {
        banner.classList.add('hidden');
      }
      if (dismissBtn) {
        dismissBtn.addEventListener('click', function () {
          banner.classList.add('hidden');
          try { localStorage.setItem('bibisgo_support_banner_dismissed', '1'); } catch (_) {}
        });
      }
    } catch (_) {}
  }

  // Hal-Proof Guided Getting Started Tour (non-blocking, forgiving, cross-page)
  const TOUR_ACTIVE_KEY = 'bibisgo_tour_active';
  const TOUR_STEP_KEY = 'bibisgo_tour_step';
  const TOUR_DONE_KEY = 'bibisgo_tour_completed';

  function getTourSteps() {
    const el = document.getElementById('guided-tour-data');
    if (!el) return [];
    try { return JSON.parse(el.textContent || '[]'); } catch (_) { return []; }
  }

  function getCompletedSet() {
    try {
      const raw = localStorage.getItem(TOUR_DONE_KEY);
      return new Set(raw ? JSON.parse(raw) : []);
    } catch (_) {
      return new Set();
    }
  }

  function saveCompletedSet(set) {
    try { localStorage.setItem(TOUR_DONE_KEY, JSON.stringify(Array.from(set))); } catch (_) {}
  }

  function markStepCompleted(idx) {
    const set = getCompletedSet();
    set.add(idx);
    saveCompletedSet(set);
  }

  function renderTourBanner() {
    const banner = document.getElementById('guided-tour-banner');
    if (!banner) return;
    const steps = getTourSteps();
    if (!steps.length) return;

    let active = false;
    let stepIdx = 0;
    try {
      active = localStorage.getItem(TOUR_ACTIVE_KEY) === '1';
      stepIdx = parseInt(localStorage.getItem(TOUR_STEP_KEY) || '0', 10) || 0;
    } catch (_) {}

    if (!active) {
      banner.classList.add('hidden');
      return;
    }
    if (stepIdx < 0) stepIdx = 0;
    if (stepIdx >= steps.length) stepIdx = steps.length - 1;

    const step = steps[stepIdx];
    const ds = document.body.dataset;
    const hasProject = ds.hasProject === 'true';
    const pct = Math.round(((stepIdx + 1) / steps.length) * 100);
    const targetPath = (step.needsProject && !hasProject) ? '/samples' : step.path;
    const onTargetPage = window.location.pathname === targetPath || (targetPath !== '/' && window.location.pathname.startsWith(targetPath + '/'));

    if (onTargetPage) {
      markStepCompleted(stepIdx);
    }

    banner.innerHTML = '';
    const head = document.createElement('div');
    head.className = 'tour-banner-head';

    const titleWrap = document.createElement('div');
    titleWrap.innerHTML = `<strong>🧭 ${ds.tourGuideLabel || 'Getting Started'} — ${ds.tourStepLabel || 'Step'} ${stepIdx + 1} ${ds.tourOfLabel || 'of'} ${steps.length}:</strong> `;
    const stepTitleSpan = document.createElement('span');
    stepTitleSpan.style.fontWeight = '650';
    stepTitleSpan.textContent = step.title;
    titleWrap.appendChild(stepTitleSpan);
    head.appendChild(titleWrap);

    const nav = document.createElement('div');
    nav.className = 'actions-row';

    if (!onTargetPage) {
      const goLink = document.createElement('a');
      goLink.href = targetPath;
      goLink.className = 'btn btn-primary btn-sm';
      goLink.textContent = (ds.tourGoLabel || 'Take me there') + ' →';
      nav.appendChild(goLink);
    }

    if (stepIdx > 0) {
      const prevBtn = document.createElement('button');
      prevBtn.type = 'button';
      prevBtn.className = 'btn btn-sm';
      prevBtn.textContent = '← ' + (ds.tourPrevLabel || 'Prev');
      prevBtn.addEventListener('click', () => window.BibisgoGoTourStep(stepIdx - 1));
      nav.appendChild(prevBtn);
    }

    if (stepIdx + 1 < steps.length) {
      const nextBtn = document.createElement('button');
      nextBtn.type = 'button';
      nextBtn.className = 'btn btn-primary btn-sm';
      nextBtn.textContent = (ds.tourNextLabel || 'Next') + ' →';
      nextBtn.addEventListener('click', () => {
        markStepCompleted(stepIdx);
        window.BibisgoGoTourStep(stepIdx + 1);
      });
      nav.appendChild(nextBtn);
    } else {
      const finishBtn = document.createElement('button');
      finishBtn.type = 'button';
      finishBtn.className = 'btn btn-primary btn-sm';
      finishBtn.textContent = '✅ ' + (ds.tourDoneLabel || 'Finish Tour');
      finishBtn.addEventListener('click', () => {
        markStepCompleted(stepIdx);
        window.BibisgoExitTour();
        showToast('🎉 ' + (ds.tourDoneLabel || 'Tour complete!'));
      });
      nav.appendChild(finishBtn);
    }

    const exitBtn = document.createElement('button');
    exitBtn.type = 'button';
    exitBtn.className = 'btn btn-sm';
    exitBtn.textContent = ds.tourExitLabel || 'Exit';
    exitBtn.addEventListener('click', () => window.BibisgoExitTour());
    nav.appendChild(exitBtn);

    head.appendChild(nav);
    banner.appendChild(head);

    const bar = document.createElement('div');
    bar.className = 'tour-progress-bar';
    const fill = document.createElement('div');
    fill.className = 'tour-progress-fill';
    fill.style.width = pct + '%';
    bar.appendChild(fill);
    banner.appendChild(bar);

    const bodyP = document.createElement('div');
    bodyP.style.fontSize = '0.9rem';
    bodyP.style.marginBottom = '0.35rem';
    bodyP.textContent = step.body;
    banner.appendChild(bodyP);

    if (step.tip) {
      const tipDiv = document.createElement('div');
      tipDiv.style.fontSize = '0.82rem';
      tipDiv.style.color = 'var(--text-muted)';
      tipDiv.textContent = '💡 ' + step.tip;
      banner.appendChild(tipDiv);
    }

    banner.classList.remove('hidden');
  }

  function syncGuideChecklist() {
    const grid = document.getElementById('guide-steps-grid');
    if (!grid) return;
    const steps = getTourSteps();
    const completed = getCompletedSet();
    const total = steps.length || 9;

    grid.querySelectorAll('[data-guide-step]').forEach(function (card) {
      const idx = parseInt(card.dataset.guideStep, 10);
      const isDone = completed.has(idx);
      card.classList.toggle('completed', isDone);
      const chk = card.querySelector('[data-guide-check]');
      if (chk) {
        chk.checked = isDone;
        if (!chk.dataset.bound) {
          chk.dataset.bound = '1';
          chk.addEventListener('change', function () {
            const set = getCompletedSet();
            if (chk.checked) set.add(idx);
            else set.delete(idx);
            saveCompletedSet(set);
            syncGuideChecklist();
          });
        }
      }
    });

    const badge = document.getElementById('guide-progress-badge');
    const fill = document.getElementById('guide-progress-fill');
    if (badge) badge.textContent = `${completed.size} / ${total}`;
    if (fill) fill.style.width = Math.round((completed.size / total) * 100) + '%';
  }

  window.BibisgoStartTour = function (stepIdx) {
    const steps = getTourSteps();
    const idx = Math.max(0, Math.min((steps.length || 1) - 1, stepIdx || 0));
    try {
      localStorage.setItem(TOUR_ACTIVE_KEY, '1');
      localStorage.setItem(TOUR_STEP_KEY, String(idx));
    } catch (_) {}
    const step = steps[idx];
    const hasProject = document.body.dataset.hasProject === 'true';
    const targetPath = step ? ((step.needsProject && !hasProject) ? '/samples' : step.path) : '/samples';
    if (window.location.pathname !== targetPath) {
      window.location.href = targetPath;
    } else {
      renderTourBanner();
    }
  };

  window.BibisgoGoTourStep = function (stepIdx) {
    const steps = getTourSteps();
    const idx = Math.max(0, Math.min((steps.length || 1) - 1, stepIdx));
    try {
      localStorage.setItem(TOUR_ACTIVE_KEY, '1');
      localStorage.setItem(TOUR_STEP_KEY, String(idx));
    } catch (_) {}
    const step = steps[idx];
    const hasProject = document.body.dataset.hasProject === 'true';
    const targetPath = step ? ((step.needsProject && !hasProject) ? '/samples' : step.path) : '/samples';
    if (window.location.pathname !== targetPath) {
      window.location.href = targetPath;
    } else {
      renderTourBanner();
      syncGuideChecklist();
    }
  };

  window.BibisgoExitTour = function () {
    try { localStorage.setItem(TOUR_ACTIVE_KEY, '0'); } catch (_) {}
    renderTourBanner();
    syncGuideChecklist();
  };

  window.BibisgoResetTour = function () {
    try {
      localStorage.removeItem(TOUR_DONE_KEY);
      localStorage.removeItem(TOUR_STEP_KEY);
      localStorage.setItem(TOUR_ACTIVE_KEY, '0');
    } catch (_) {}
    renderTourBanner();
    syncGuideChecklist();
    showToast('Tutorial progress reset');
  };

  function adjustFieldHelpPosition(wrap) {
    const tip = wrap ? wrap.querySelector('.field-help-tip') : null;
    if (!tip) return;
    tip.classList.remove('align-left', 'align-right');
    const rect = tip.getBoundingClientRect();
    if (rect.left < 10) {
      tip.classList.add('align-left');
    } else if (rect.right > window.innerWidth - 10) {
      tip.classList.add('align-right');
    }
  }

  function initFieldHelpTooltips() {
    if (document.body.dataset.fieldHelpWired === '1') return;
    document.body.dataset.fieldHelpWired = '1';

    document.addEventListener('click', function (e) {
      const btn = e.target.closest('.field-help-btn');
      if (btn) {
        e.preventDefault();
        e.stopPropagation();
        const wrap = btn.closest('.field-help');
        const wasOpen = wrap.classList.contains('is-open');
        document.querySelectorAll('.field-help.is-open').forEach(function (el) {
          el.classList.remove('is-open');
        });
        if (!wasOpen) {
          wrap.classList.add('is-open');
          adjustFieldHelpPosition(wrap);
        }
        return;
      }
      if (!e.target.closest('.field-help')) {
        document.querySelectorAll('.field-help.is-open').forEach(function (el) {
          el.classList.remove('is-open');
        });
      }
    });

    document.addEventListener('mouseover', function (e) {
      const wrap = e.target.closest('.field-help');
      if (wrap) adjustFieldHelpPosition(wrap);
    });

    document.addEventListener('focusin', function (e) {
      const wrap = e.target.closest('.field-help');
      if (wrap) adjustFieldHelpPosition(wrap);
    });

    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') {
        document.querySelectorAll('.field-help.is-open').forEach(function (el) {
          el.classList.remove('is-open');
        });
      }
    });
  }

  document.addEventListener('DOMContentLoaded', function () {
    initSortableGrids(document);
    initSupportBanner();
    initFieldHelpTooltips();
    renderTourBanner();
    syncGuideChecklist();
  });
  document.body.addEventListener('htmx:afterSwap', function (evt) {
    initSortableGrids(evt.target);
  });
})();
