// Bibis-go Standalone Quill v2 Bridge:
// Formatting parity, live word/char counts, 60s autosave, Regex Find & Replace,
// and custom right-click Spellcheck + Formatting context menu.
(function () {
  'use strict';

  const WORD_RE_1 = /[a-zA-Z0-9_\-'’\.,\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u00ff\u0100-\u017f\u0180-\u024f\u0370-\u0373\u0376-\u0376\u037b-\u037d\u0388-\u03ff\u0400-\u04FF]+|[\u4E00-\u9FFF\u3400-\u4dbf\uf900-\ufaff\u3040-\u309f\uac00-\ud7af]+|\w+/g;
  const WORD_RE_2 = /[a-zA-Z0-9_\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u00ff\u0100-\u017f\u0180-\u024f\u0370-\u0373\u0376-\u0376\u037b-\u037d\u0388-\u03ff\u0400-\u04FF]+|[\u4E00-\u9FFF\u3400-\u4dbf\uf900-\ufaff\u3040-\u309f\uac00-\ud7af]+|\w+/g;

  const SPECIAL_CHARS = ['«', '»', '—', '–', '“', '”', '„', '‘', '’', '‚', '′', '″', '…'];

  function countText(plain, mode) {
    const norm = plain.normalize('NFD').replace(/[\u0300-\u036f]/g, '');
    const chars = norm.replace(/\n/g, '').trim().length;
    const re = mode === 'hyphenated-contracted-possessive-2-word' ? WORD_RE_2 : WORD_RE_1;
    const matches = norm.match(re);
    return { words: matches ? matches.length : 0, characters: chars };
  }

  function initQuillEditors(root) {
    if (typeof Quill === 'undefined') return;

    (root || document).querySelectorAll('[data-quill-editor]').forEach(function (shell) {
      if (shell.dataset.quillInit === '1') return;
      shell.dataset.quillInit = '1';

      const form = shell.closest('form');
      const hiddenInput = form ? form.querySelector('input[name="html"]') : null;
      const mountEl = shell.querySelector('.quill-mount');
      const toolbarEl = shell.querySelector('.quill-toolbar');
      if (!mountEl) return;

      const wordCountMode = shell.dataset.wordCountMode || 'hyphenated-contracted-possessive-1-word';
      const autoSave = shell.dataset.autosave === 'true';
      const spellCheck = shell.dataset.spellcheck !== 'false';
      const projectLang = shell.dataset.lang || 'en-us';

      const quill = new Quill(mountEl, {
        theme: 'snow',
        modules: {
          toolbar: toolbarEl || [
            ['bold', 'italic', 'underline', 'strike'],
            [{ align: [] }],
            [{ list: 'ordered' }, { list: 'bullet' }],
            [{ background: ['#ffff00', '#00ff00', '#00ffff', '#ffa500', '#ff85fa', '#ff0000', false] }],
            ['clean']
          ],
          history: { delay: 600, maxStack: 200, userOnly: true }
        }
      });

      // Enable native WebView spellcheck with project language
      quill.root.setAttribute('spellcheck', spellCheck ? 'true' : 'false');
      quill.root.setAttribute('lang', projectLang);

      // Load initial HTML cleanly
      if (hiddenInput && hiddenInput.value) {
        quill.clipboard.dangerouslyPasteHTML(hiddenInput.value);
      }

      // Sync hidden input & live word/char counts
      let dirty = false;
      const wordEl = shell.querySelector('[data-live-words]');
      const charEl = shell.querySelector('[data-live-chars]');
      const dirtyEl = shell.querySelector('[data-dirty-indicator]');

      function syncToForm() {
        if (hiddenInput) {
          hiddenInput.value = quill.getSemanticHTML ? quill.getSemanticHTML() : quill.root.innerHTML;
        }
        const c = countText(quill.getText(), wordCountMode);
        if (wordEl) wordEl.textContent = String(c.words);
        if (charEl) charEl.textContent = String(c.characters);
      }
      syncToForm();

      quill.on('text-change', function () {
        dirty = true;
        if (dirtyEl) dirtyEl.textContent = 'Unsaved changes';
        syncToForm();
      });

      // Ensure form submits latest Quill HTML (for both HTMX and regular POST)
      if (form) {
        form.addEventListener('submit', syncToForm);
        form.addEventListener('htmx:configRequest', function (evt) {
          syncToForm();
          if (hiddenInput) {
            evt.detail.parameters['html'] = hiddenInput.value;
          }
        });
        form.addEventListener('htmx:afterRequest', function (evt) {
          if (evt.detail.successful) {
            dirty = false;
            if (dirtyEl) dirtyEl.textContent = 'Saved';
          }
        });
      }

      // 60-second Autosave
      let autoSaveTimer = null;
      if (autoSave && form) {
        autoSaveTimer = setInterval(function () {
          if (dirty && document.body.contains(shell)) {
            const btn = form.querySelector('[data-editor-save-btn]');
            if (btn) btn.click();
          } else if (!document.body.contains(shell)) {
            clearInterval(autoSaveTimer);
          }
        }, 60000);
      }

      // Special characters buttons
      shell.querySelectorAll('[data-insert-char]').forEach(function (btn) {
        btn.addEventListener('click', function (e) {
          e.preventDefault();
          const ch = btn.dataset.insertChar;
          const sel = quill.getSelection(true);
          const idx = sel ? sel.index : quill.getLength() - 1;
          quill.insertText(idx, ch, 'user');
          quill.setSelection(idx + ch.length, 0, 'user');
        });
      });

      // Undo / Redo toolbar buttons
      const undoBtn = shell.querySelector('[data-quill-undo]');
      if (undoBtn) undoBtn.addEventListener('click', () => quill.history.undo());
      const redoBtn = shell.querySelector('[data-quill-redo]');
      if (redoBtn) redoBtn.addEventListener('click', () => quill.history.redo());

      // In-Editor Find & Replace (with Regex support!)
      initInEditorFindReplace(shell, quill, syncToForm);

      // Custom Right-Click Context Menu (Go .bibidic Spellcheck + Add to Dictionary + Formatting)
      initEditorContextMenu(shell, quill);
    });
  }

  function initInEditorFindReplace(shell, quill, syncToForm) {
    const findBar = shell.querySelector('[data-find-bar]');
    const toggleBtn = shell.querySelector('[data-toggle-find]');
    if (!findBar) return;

    const qInput = findBar.querySelector('[data-find-query]');
    const rInput = findBar.querySelector('[data-find-replace]');
    const regexChk = findBar.querySelector('[data-find-regex]');
    const caseChk = findBar.querySelector('[data-find-case]');
    const wholeChk = findBar.querySelector('[data-find-whole]');
    const countEl = findBar.querySelector('[data-find-count]');

    let matches = [];
    let currentIdx = -1;

    function buildRegex() {
      const q = qInput.value;
      if (!q) return null;
      let pat = regexChk && regexChk.checked ? q : q.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
      if (wholeChk && wholeChk.checked) {
        pat = '(?<![\\p{L}\\p{N}_])(?:' + pat + ')(?![\\p{L}\\p{N}_])';
      }
      const flags = 'gu' + (caseChk && caseChk.checked ? '' : 'i');
      try {
        return new RegExp(pat, flags);
      } catch (err) {
        if (countEl) countEl.textContent = 'Invalid regex';
        return null;
      }
    }

    function computeMatches() {
      matches = [];
      currentIdx = -1;
      const re = buildRegex();
      if (!re) {
        if (countEl && !qInput.value) countEl.textContent = '';
        return;
      }
      const text = quill.getText();
      let m;
      while ((m = re.exec(text)) !== null) {
        if (m[0].length === 0) {
          re.lastIndex++;
          continue;
        }
        matches.push({ index: m.index, length: m[0].length, match: m[0], groups: m });
      }
      if (countEl) {
        countEl.textContent = matches.length ? `0 / ${matches.length}` : 'No matches';
      }
    }

    function selectMatch(idx) {
      if (matches.length === 0) return;
      currentIdx = ((idx % matches.length) + matches.length) % matches.length;
      const m = matches[currentIdx];
      quill.setSelection(m.index, m.length, 'user');
      if (countEl) countEl.textContent = `${currentIdx + 1} / ${matches.length}`;
    }

    function toggleFind() {
      findBar.classList.toggle('hidden');
      if (!findBar.classList.contains('hidden')) {
        qInput.focus();
        computeMatches();
      }
    }

    if (toggleBtn) toggleBtn.addEventListener('click', toggleFind);
    shell.addEventListener('keydown', function (e) {
      if ((e.ctrlKey || e.metaKey) && (e.key.toLowerCase() === 'f' || e.key.toLowerCase() === 'h')) {
        e.preventDefault();
        if (findBar.classList.contains('hidden')) {
          findBar.classList.remove('hidden');
        }
        qInput.focus();
        qInput.select();
        computeMatches();
      }
    });

    [qInput, regexChk, caseChk, wholeChk].forEach(el => {
      if (el) el.addEventListener('input', () => { computeMatches(); if (matches.length) selectMatch(0); });
    });

    const nextBtn = findBar.querySelector('[data-find-next]');
    if (nextBtn) nextBtn.addEventListener('click', () => {
      if (matches.length === 0) computeMatches();
      selectMatch(currentIdx + 1);
    });
    const prevBtn = findBar.querySelector('[data-find-prev]');
    if (prevBtn) prevBtn.addEventListener('click', () => {
      if (matches.length === 0) computeMatches();
      selectMatch(currentIdx - 1);
    });

    const repOneBtn = findBar.querySelector('[data-replace-one]');
    if (repOneBtn) repOneBtn.addEventListener('click', () => {
      if (matches.length === 0) computeMatches();
      if (matches.length === 0) return;
      if (currentIdx < 0) selectMatch(0);
      const m = matches[currentIdx];
      const re = buildRegex();
      let rep = rInput.value;
      if (regexChk && regexChk.checked && re) {
        rep = m.match.replace(new RegExp(re.source, re.flags.replace('g', '')), rInput.value);
      }
      const fmt = quill.getFormat(m.index, 1);
      quill.deleteText(m.index, m.length, 'user');
      quill.insertText(m.index, rep, fmt, 'user');
      syncToForm();
      computeMatches();
      if (matches.length) selectMatch(currentIdx);
    });

    const repAllBtn = findBar.querySelector('[data-replace-all]');
    if (repAllBtn) repAllBtn.addEventListener('click', () => {
      computeMatches();
      if (matches.length === 0) return;
      const re = buildRegex();
      const singleRe = re ? new RegExp(re.source, re.flags.replace('g', '')) : null;
      const total = matches.length;
      for (let i = matches.length - 1; i >= 0; i--) {
        const m = matches[i];
        let rep = rInput.value;
        if (regexChk && regexChk.checked && singleRe) {
          rep = m.match.replace(singleRe, rInput.value);
        }
        const fmt = quill.getFormat(m.index, 1);
        quill.deleteText(m.index, m.length, 'user');
        quill.insertText(m.index, rep, fmt, 'user');
      }
      syncToForm();
      computeMatches();
      if (window.BibisgoToast) window.BibisgoToast(`Replaced ${total} match(es)`);
    });

    const closeBtn = findBar.querySelector('[data-find-close]');
    if (closeBtn) closeBtn.addEventListener('click', () => findBar.classList.add('hidden'));
  }

  function getWordAtSelection(quill) {
    const sel = quill.getSelection();
    if (!sel) return null;
    const text = quill.getText();
    if (sel.length > 0) {
      const selected = text.slice(sel.index, sel.index + sel.length).trim();
      if (selected && !/\s/.test(selected)) {
        return { word: selected, index: sel.index, length: sel.length };
      }
      return null;
    }
    let start = sel.index;
    let end = sel.index;
    const isWordChar = c => /[\p{L}\p{N}'’\-]/u.test(c);
    while (start > 0 && isWordChar(text[start - 1])) start--;
    while (end < text.length && isWordChar(text[end])) end++;
    if (end > start) {
      return { word: text.slice(start, end), index: start, length: end - start };
    }
    return null;
  }

  function initEditorContextMenu(shell, quill) {
    let menu = document.getElementById('editor-context-menu');
    if (!menu) {
      menu = document.createElement('div');
      menu.id = 'editor-context-menu';
      menu.className = 'custom-context-menu hidden';
      document.body.appendChild(menu);
      document.addEventListener('click', () => menu.classList.add('hidden'));
    }

    quill.root.addEventListener('contextmenu', async function (e) {
      e.preventDefault();
      const wordInfo = getWordAtSelection(quill);
      let spellData = { loaded: false, misspelled: false, suggestions: [] };

      if (wordInfo && wordInfo.word) {
        try {
          const resp = await fetch('/api/spellcheck/suggest', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ word: wordInfo.word })
          });
          if (resp.ok) spellData = await resp.json();
        } catch (_) {}
      }

      menu.innerHTML = '';

      function addItem(label, shortcut, handler) {
        const btn = document.createElement('button');
        btn.type = 'button';
        const span = document.createElement('span');
        span.textContent = label;
        btn.appendChild(span);
        if (shortcut) {
          const sm = document.createElement('small');
          sm.style.opacity = '0.6';
          sm.textContent = shortcut;
          btn.appendChild(sm);
        }
        btn.addEventListener('click', function () {
          menu.classList.add('hidden');
          handler();
        });
        menu.appendChild(btn);
      }
      function addSep() {
        const d = document.createElement('div');
        d.className = 'ctx-sep';
        menu.appendChild(d);
      }

      if (wordInfo && spellData.misspelled) {
        const hdr = document.createElement('div');
        hdr.className = 'ctx-header';
        hdr.textContent = 'Spelling';
        menu.appendChild(hdr);

        if (spellData.suggestions && spellData.suggestions.length > 0) {
          spellData.suggestions.forEach(s => {
            addItem(s, '', () => {
              quill.deleteText(wordInfo.index, wordInfo.length, 'user');
              quill.insertText(wordInfo.index, s, 'user');
            });
          });
        }
        addItem(`Add "${wordInfo.word}" to dictionary`, '', async () => {
          await fetch('/api/spellcheck/add-word', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ word: wordInfo.word })
          });
          if (window.BibisgoToast) window.BibisgoToast(`Added "${wordInfo.word}" to project dictionary`);
        });
        addSep();
      }

      addItem('Bold', 'Ctrl+B', () => {
        const fmt = quill.getFormat();
        quill.format('bold', !fmt.bold, 'user');
      });
      addItem('Italic', 'Ctrl+I', () => {
        const fmt = quill.getFormat();
        quill.format('italic', !fmt.italic, 'user');
      });
      addItem('Underline', 'Ctrl+U', () => {
        const fmt = quill.getFormat();
        quill.format('underline', !fmt.underline, 'user');
      });
      addItem('Strikethrough', '', () => {
        const fmt = quill.getFormat();
        quill.format('strike', !fmt.strike, 'user');
      });
      addSep();
      addItem('Cut', 'Ctrl+X', () => document.execCommand('cut'));
      addItem('Copy', 'Ctrl+C', () => document.execCommand('copy'));
      addItem('Paste', 'Ctrl+V', async () => {
        if (navigator.clipboard && navigator.clipboard.readText) {
          try {
            const txt = await navigator.clipboard.readText();
            const sel = quill.getSelection(true);
            quill.insertText(sel ? sel.index : quill.getLength() - 1, txt, 'user');
            return;
          } catch (_) {}
        }
        document.execCommand('paste');
      });

      const x = Math.min(e.clientX, window.innerWidth - 220);
      const y = Math.min(e.clientY, window.innerHeight - 280);
      menu.style.left = x + 'px';
      menu.style.top = y + 'px';
      menu.classList.remove('hidden');
    });
  }

  document.addEventListener('DOMContentLoaded', () => initQuillEditors(document));
  document.body.addEventListener('htmx:afterSwap', evt => initQuillEditors(evt.target));
})();
