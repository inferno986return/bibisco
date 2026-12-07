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
          }).then(() => showToast('Order updated'));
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

  document.addEventListener('DOMContentLoaded', function () {
    initSortableGrids(document);
  });
  document.body.addEventListener('htmx:afterSwap', function (evt) {
    initSortableGrids(evt.target);
  });
})();
