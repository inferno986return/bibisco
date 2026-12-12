// Bibis-go Standalone Quill v2 Bridge:
// Formatting parity, live word/char counts, 60s autosave, Regex Find & Replace,
// and custom right-click Spellcheck + Formatting context menu.
(function () {
  'use strict';

  const WORD_RE_1 = /[a-zA-Z0-9_\-'’\.,\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u00ff\u0100-\u017f\u0180-\u024f\u0370-\u0373\u0376-\u0376\u037b-\u037d\u0388-\u03ff\u0400-\u04FF\u05D0-\u05EA\u05F0-\u05F4\u0621-\u064A\u0660-\u0669\u0671-\u06D3\u06D5\u06EE-\u06FF\u0750-\u077F\u08A0-\u08FF\u200C\uFB50-\uFDFF\uFE70-\uFEFF]+|[\u4E00-\u9FFF\u3400-\u4dbf\uf900-\ufaff\u3040-\u309f\uac00-\ud7af]+|\w+/g;
  const WORD_RE_2 = /[a-zA-Z0-9_\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u00ff\u0100-\u017f\u0180-\u024f\u0370-\u0373\u0376-\u0376\u037b-\u037d\u0388-\u03ff\u0400-\u04FF\u05D0-\u05EA\u05F0-\u05F4\u0621-\u064A\u0660-\u0669\u0671-\u06D3\u06D5\u06EE-\u06FF\u0750-\u077F\u08A0-\u08FF\u200C\uFB50-\uFDFF\uFE70-\uFEFF]+|[\u4E00-\u9FFF\u3400-\u4dbf\uf900-\ufaff\u3040-\u309f\uac00-\ud7af]+|\w+/g;

  const SPECIAL_CHARS = ['«', '»', '—', '–', '“', '”', '„', '‘', '’', '‚', '′', '″', '…'];

  function countText(plain, mode) {
    const norm = plain.normalize('NFD').replace(/[\u0300-\u036f\u0591-\u05bd\u05bf\u05c1\u05c2\u05c4\u05c5\u05c7\u064b-\u065f\u0670]/g, '');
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
      const projectDir = shell.dataset.projectDir || 'ltr';

      const quill = new Quill(mountEl, {
        theme: 'snow',
        modules: {
          toolbar: toolbarEl || [
            ['bold', 'italic', 'underline', 'strike'],
            [{ align: [] }, { direction: 'rtl' }],
            [{ list: 'ordered' }, { list: 'bullet' }],
            [{ background: ['#ffff00', '#00ff00', '#00ffff', '#ffa500', '#ff85fa', '#ff0000', false] }],
            ['clean']
          ],
          history: { delay: 600, maxStack: 200, userOnly: true }
        }
      });

      // Enable native WebView spellcheck with project language & text direction (LTR/RTL)
      quill.root.setAttribute('spellcheck', spellCheck ? 'true' : 'false');
      quill.root.setAttribute('lang', projectLang);
      quill.root.setAttribute('dir', projectDir);

      // Load initial HTML cleanly
      if (hiddenInput && hiddenInput.value) {
        quill.clipboard.dangerouslyPasteHTML(hiddenInput.value);
      }

      // Sync hidden input & live word/char counts
      let dirty = false;
      const wordEl = shell.querySelector('[data-live-words]');
      const charEl = shell.querySelector('[data-live-chars]');
      function setDirtyIndicator(text) {
        const ind = shell.querySelector('[data-dirty-indicator]');
        if (ind) ind.textContent = text;
      }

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
        setDirtyIndicator(shell.dataset.labelUnsaved || 'Unsaved changes');
        syncToForm();
      });

      // Ensure form submits latest Quill HTML (for both HTMX and regular POST)
      if (form) {
        form.addEventListener('input', function (evt) {
          if (evt.target && evt.target.matches('input:not([type="hidden"]), select, textarea')) {
            dirty = true;
            setDirtyIndicator(shell.dataset.labelUnsaved || 'Unsaved changes');
          }
        });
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

      // Optional Vim Modal Keybindings (disabled by default; enabled via Settings)
      if (shell.dataset.vimMode === 'true') {
        initVimMode(shell, quill, form);
      }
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

  function initVimMode(shell, quill, form) {
    const modeBadge = shell.querySelector('[data-vim-mode-badge]');
    const pendingEl = shell.querySelector('[data-vim-pending]');
    const cmdBar = shell.querySelector('[data-vim-cmd-bar]');
    const cmdInput = shell.querySelector('[data-vim-cmd-input]');

    let mode = 'normal'; // 'normal' | 'insert' | 'visual' | 'visual-line'
    let pendingOp = '';  // '' | 'd' | 'c' | 'y' | 'g'
    let countStr = '';
    let visualAnchor = 0;
    let yankReg = '';
    let yankLinewise = false;

    function maxEditableIdx(text) {
      return Math.max(0, text.length - 1);
    }

    function clampIdx(text, idx) {
      const m = maxEditableIdx(text);
      return Math.max(0, Math.min(m, idx));
    }

    function curIndex() {
      const sel = quill.getSelection(true);
      return sel ? sel.index : 0;
    }

    function lineBounds(text, idx) {
      const m = maxEditableIdx(text);
      const pos = Math.max(0, Math.min(m, idx));
      let start = pos;
      while (start > 0 && text[start - 1] !== '\n') start--;
      let end = pos;
      while (end < m && text[end] !== '\n') end++;
      return { start, end };
    }

    function firstNonBlank(text, start, end) {
      let i = start;
      while (i < end && (text[i] === ' ' || text[i] === '\t')) i++;
      return i;
    }

    function isWordCh(ch) {
      return /[\p{L}\p{N}_]/u.test(ch);
    }

    function nextWordStart(text, idx) {
      const m = maxEditableIdx(text);
      let i = clampIdx(text, idx);
      if (i >= m) return m;
      if (isWordCh(text[i])) {
        while (i < m && isWordCh(text[i])) i++;
      } else if (!/\s/.test(text[i])) {
        while (i < m && !isWordCh(text[i]) && !/\s/.test(text[i])) i++;
      }
      while (i < m && /\s/.test(text[i])) i++;
      return i;
    }

    function prevWordStart(text, idx) {
      let i = clampIdx(text, idx);
      if (i === 0) return 0;
      i--;
      while (i > 0 && /\s/.test(text[i])) i--;
      if (isWordCh(text[i])) {
        while (i > 0 && isWordCh(text[i - 1])) i--;
      } else {
        while (i > 0 && !isWordCh(text[i - 1]) && !/\s/.test(text[i - 1])) i--;
      }
      return i;
    }

    function wordEnd(text, idx) {
      const m = maxEditableIdx(text);
      let i = clampIdx(text, idx);
      if (i >= m) return m;
      i++;
      while (i < m && /\s/.test(text[i])) i++;
      if (i < m && isWordCh(text[i])) {
        while (i + 1 < m && isWordCh(text[i + 1])) i++;
      } else {
        while (i + 1 < m && !isWordCh(text[i + 1]) && !/\s/.test(text[i + 1])) i++;
      }
      return Math.min(m, i);
    }

    function moveVertical(text, idx, delta) {
      const cur = lineBounds(text, idx);
      const col = idx - cur.start;
      let target = idx;
      if (delta > 0) {
        let end = cur.end;
        for (let step = 0; step < delta; step++) {
          if (end >= maxEditableIdx(text)) break;
          const next = lineBounds(text, end + 1);
          target = Math.min(next.end, next.start + col);
          end = next.end;
        }
      } else if (delta < 0) {
        let start = cur.start;
        for (let step = 0; step < -delta; step++) {
          if (start <= 0) break;
          const prev = lineBounds(text, start - 1);
          target = Math.min(prev.end, prev.start + col);
          start = prev.start;
        }
      }
      return target;
    }

    function nextParagraph(text, idx) {
      const m = maxEditableIdx(text);
      let b = lineBounds(text, idx);
      if (b.end < m) {
        return lineBounds(text, b.end + 1).start;
      }
      return m;
    }

    function prevParagraph(text, idx) {
      let b = lineBounds(text, idx);
      if (b.start > 0) {
        return lineBounds(text, b.start - 1).start;
      }
      return 0;
    }

    function updateUI() {
      shell.classList.remove('vim-mode-normal', 'vim-mode-insert', 'vim-mode-visual');
      if (mode === 'insert') {
        shell.classList.add('vim-mode-insert');
        if (modeBadge) {
          modeBadge.textContent = '-- INSERT --';
          modeBadge.className = 'vim-badge vim-badge-insert';
        }
      } else if (mode === 'visual' || mode === 'visual-line') {
        shell.classList.add('vim-mode-visual');
        if (modeBadge) {
          modeBadge.textContent = mode === 'visual-line' ? '-- VISUAL LINE --' : '-- VISUAL --';
          modeBadge.className = 'vim-badge vim-badge-visual';
        }
      } else {
        shell.classList.add('vim-mode-normal');
        if (modeBadge) {
          modeBadge.textContent = '-- NORMAL --';
          modeBadge.className = 'vim-badge vim-badge-normal';
        }
      }
      if (pendingEl) {
        pendingEl.textContent = countStr + pendingOp;
      }
    }

    function clearPending() {
      pendingOp = '';
      countStr = '';
      updateUI();
    }

    function setMode(nextMode) {
      mode = nextMode;
      pendingOp = '';
      countStr = '';
      updateUI();
    }

    function setVisualHead(text, head) {
      head = clampIdx(text, head);
      if (mode === 'visual-line') {
        const a = lineBounds(text, Math.min(visualAnchor, head));
        const b = lineBounds(text, Math.max(visualAnchor, head));
        const end = b.end < text.length - 1 ? b.end + 1 : b.end;
        quill.setSelection(a.start, Math.max(1, end - a.start), 'user');
      } else {
        const lo = Math.min(visualAnchor, head);
        const hi = Math.max(visualAnchor, head);
        quill.setSelection(lo, Math.max(1, hi - lo + 1), 'user');
      }
    }

    function applyOperatorRange(op, start, end, linewise) {
      const text = quill.getText();
      const m = maxEditableIdx(text);
      start = Math.max(0, Math.min(m, start));
      end = Math.max(start, Math.min(text.length - 1, end));
      if (linewise && end < text.length && text[end] === '\n') {
        end++;
      }
      const len = end - start;
      if (len <= 0) {
        if (op === 'c') setMode('insert');
        else clearPending();
        return;
      }
      yankReg = text.slice(start, end);
      yankLinewise = !!linewise;

      if (op === 'y') {
        quill.setSelection(start, 0, 'user');
        if (window.BibisgoToast) window.BibisgoToast('Yanked');
        setMode('normal');
      } else if (op === 'd') {
        quill.deleteText(start, len, 'user');
        quill.setSelection(clampIdx(quill.getText(), start), 0, 'user');
        setMode('normal');
      } else if (op === 'c') {
        if (linewise && yankReg.endsWith('\n')) {
          quill.deleteText(start, Math.max(0, len - 1), 'user');
        } else {
          quill.deleteText(start, len, 'user');
        }
        quill.setSelection(start, 0, 'user');
        setMode('insert');
      }
    }

    function openCommandBar() {
      if (!cmdBar || !cmdInput) return;
      cmdBar.classList.remove('hidden');
      cmdInput.value = '';
      cmdInput.focus();
    }

    function closeCommandBar() {
      if (!cmdBar || !cmdInput) return;
      cmdBar.classList.add('hidden');
      cmdInput.value = '';
      quill.focus();
    }

    if (cmdInput) {
      cmdInput.addEventListener('keydown', function (e) {
        if (e.key === 'Escape') {
          e.preventDefault();
          e.stopPropagation();
          closeCommandBar();
        } else if (e.key === 'Enter') {
          e.preventDefault();
          e.stopPropagation();
          const cmd = cmdInput.value.trim();
          closeCommandBar();
          if (cmd === 'w' || cmd === 'write' || cmd === 'wq' || cmd === 'x') {
            const saveBtn = form ? form.querySelector('[data-editor-save-btn]') : null;
            if (saveBtn) saveBtn.click();
            if ((cmd === 'wq' || cmd === 'x') && document.body.classList.contains('editor-fullscreen')) {
              window.BibisgoToggleFullscreen();
            }
          } else if (cmd === 'q' || cmd === 'q!') {
            if (document.body.classList.contains('editor-fullscreen')) {
              window.BibisgoToggleFullscreen();
            } else if (window.BibisgoToast) {
              window.BibisgoToast('Use sidebar or Back button to leave this page');
            }
          } else if (cmd) {
            if (window.BibisgoToast) window.BibisgoToast('Unknown Vim command: :' + cmd);
          }
        }
      });
    }

    // Track visual head when moving in Visual mode
    let visualHead = 0;

    quill.root.addEventListener('keydown', function (e) {
      // Allow browser/app modifier shortcuts except Ctrl+[ (Esc) and Ctrl+r (Redo)
      if ((e.ctrlKey && e.key === '[') || e.key === 'Escape') {
        if (mode !== 'normal' || pendingOp !== '' || countStr !== '') {
          e.preventDefault();
          e.stopPropagation();
          const sel = quill.getSelection();
          if (mode === 'insert' && sel && sel.index > 0) {
            quill.setSelection(sel.index - 1, 0, 'user');
          } else if (sel) {
            quill.setSelection(sel.index, 0, 'user');
          }
          setMode('normal');
        }
        return;
      }

      if (mode === 'insert') {
        return; // Normal typing in Insert mode
      }

      if (e.ctrlKey && !e.metaKey && !e.altKey && e.key.toLowerCase() === 'r') {
        e.preventDefault();
        quill.history.redo();
        return;
      }

      if (e.ctrlKey || e.metaKey || e.altKey) {
        return; // Keep Ctrl+S, Ctrl+F, Ctrl+B/I/U, etc.
      }

      const key = e.key;
      if (key === 'Shift' || key === 'Control' || key === 'Alt' || key === 'Meta' || key === 'CapsLock' || key === 'Tab' || key.startsWith('F')) {
        return;
      }

      // Intercept all editing keys in Normal & Visual modes
      e.preventDefault();
      const text = quill.getText();
      const idx = (mode === 'visual' || mode === 'visual-line') ? visualHead : curIndex();
      const count = countStr ? Math.max(1, parseInt(countStr, 10)) : 1;

      // Numeric count prefix (1-9, or 0 when already accumulating count)
      if (/^[1-9]$/.test(key) || (key === '0' && countStr !== '')) {
        countStr += key;
        updateUI();
        return;
      }

      // Handle 'g' prefix (gg -> start of document)
      if (pendingOp === 'g') {
        if (key === 'g') {
          if (mode === 'visual' || mode === 'visual-line') {
            visualHead = 0;
            setVisualHead(text, visualHead);
          } else {
            quill.setSelection(0, 0, 'user');
          }
        }
        clearPending();
        return;
      }

      // Visual mode operators
      if (mode === 'visual' || mode === 'visual-line') {
        const sel = quill.getSelection();
        if (key === 'd' || key === 'x') {
          if (sel) applyOperatorRange('d', sel.index, sel.index + sel.length, mode === 'visual-line');
          return;
        }
        if (key === 'y') {
          if (sel) applyOperatorRange('y', sel.index, sel.index + sel.length, mode === 'visual-line');
          return;
        }
        if (key === 'c') {
          if (sel) applyOperatorRange('c', sel.index, sel.index + sel.length, mode === 'visual-line');
          return;
        }
        if (key === 'v' && mode === 'visual') {
          quill.setSelection(idx, 0, 'user');
          setMode('normal');
          return;
        }
        if (key === 'V' && mode === 'visual-line') {
          quill.setSelection(idx, 0, 'user');
          setMode('normal');
          return;
        }
      }

      // Linewise doubled operators: dd, cc, yy
      if ((pendingOp === 'd' || pendingOp === 'c' || pendingOp === 'y') && key === pendingOp) {
        const b = lineBounds(text, idx);
        let end = b.end;
        for (let step = 1; step < count; step++) {
          if (end < maxEditableIdx(text)) {
            end = lineBounds(text, end + 1).end;
          }
        }
        applyOperatorRange(pendingOp, b.start, end, true);
        return;
      }

      // Compute motion target for motions (used both for cursor movement and d/c/y + motion)
      let target = null;
      let inclusive = false;
      switch (key) {
        case 'h':
        case 'ArrowLeft':
          target = clampIdx(text, idx - count);
          break;
        case 'l':
        case 'ArrowRight':
          target = clampIdx(text, idx + count);
          break;
        case 'j':
        case 'ArrowDown':
          target = moveVertical(text, idx, count);
          break;
        case 'k':
        case 'ArrowUp':
          target = moveVertical(text, idx, -count);
          break;
        case 'w':
          target = idx;
          for (let k = 0; k < count; k++) target = nextWordStart(text, target);
          break;
        case 'b':
          target = idx;
          for (let k = 0; k < count; k++) target = prevWordStart(text, target);
          break;
        case 'e':
          target = idx;
          for (let k = 0; k < count; k++) target = wordEnd(text, target);
          inclusive = true;
          break;
        case '0':
          target = lineBounds(text, idx).start;
          break;
        case '^': {
          const b = lineBounds(text, idx);
          target = firstNonBlank(text, b.start, b.end);
          break;
        }
        case '$':
          target = lineBounds(text, idx).end;
          inclusive = true;
          break;
        case 'G':
          target = maxEditableIdx(text);
          break;
        case '}':
          target = idx;
          for (let k = 0; k < count; k++) target = nextParagraph(text, target);
          break;
        case '{':
          target = idx;
          for (let k = 0; k < count; k++) target = prevParagraph(text, target);
          break;
      }

      if (target !== null) {
        if (pendingOp === 'd' || pendingOp === 'c' || pendingOp === 'y') {
          let lo = Math.min(idx, target);
          let hi = Math.max(idx, target);
          if (inclusive && hi < maxEditableIdx(text)) hi++;
          applyOperatorRange(pendingOp, lo, hi, false);
        } else if (mode === 'visual' || mode === 'visual-line') {
          visualHead = target;
          setVisualHead(text, visualHead);
          countStr = '';
          updateUI();
        } else {
          quill.setSelection(target, 0, 'user');
          clearPending();
        }
        return;
      }

      // If an operator was pending and key wasn't a recognized motion, cancel
      if (pendingOp !== '') {
        clearPending();
        return;
      }

      // Normal-mode commands
      switch (key) {
        case 'i':
          setMode('insert');
          break;
        case 'I': {
          const b = lineBounds(text, idx);
          quill.setSelection(firstNonBlank(text, b.start, b.end), 0, 'user');
          setMode('insert');
          break;
        }
        case 'a':
          quill.setSelection(clampIdx(text, idx + 1), 0, 'user');
          setMode('insert');
          break;
        case 'A':
          quill.setSelection(lineBounds(text, idx).end, 0, 'user');
          setMode('insert');
          break;
        case 'o': {
          const b = lineBounds(text, idx);
          quill.insertText(b.end, '\n', 'user');
          quill.setSelection(b.end + 1, 0, 'user');
          setMode('insert');
          break;
        }
        case 'O': {
          const b = lineBounds(text, idx);
          quill.insertText(b.start, '\n', 'user');
          quill.setSelection(b.start, 0, 'user');
          setMode('insert');
          break;
        }
        case 'v':
          visualAnchor = idx;
          visualHead = idx;
          setMode('visual');
          setVisualHead(text, idx);
          break;
        case 'V':
          visualAnchor = idx;
          visualHead = idx;
          setMode('visual-line');
          setVisualHead(text, idx);
          break;
        case 'd':
        case 'c':
        case 'y':
        case 'g':
          pendingOp = key;
          updateUI();
          break;
        case 'D':
          applyOperatorRange('d', idx, lineBounds(text, idx).end, false);
          break;
        case 'C':
          applyOperatorRange('c', idx, lineBounds(text, idx).end, false);
          break;
        case 's':
          applyOperatorRange('c', idx, Math.min(maxEditableIdx(text), idx + count), false);
          break;
        case 'x':
          applyOperatorRange('d', idx, Math.min(maxEditableIdx(text), idx + count), false);
          break;
        case 'X':
          if (idx > 0) applyOperatorRange('d', Math.max(0, idx - count), idx, false);
          break;
        case 'p':
          if (yankReg) {
            if (yankLinewise) {
              const b = lineBounds(text, idx);
              const payload = yankReg.endsWith('\n') ? yankReg.slice(0, -1) : yankReg;
              quill.insertText(b.end, '\n' + payload, 'user');
              quill.setSelection(b.end + 1, 0, 'user');
            } else {
              const ins = clampIdx(text, idx + 1);
              quill.insertText(ins, yankReg, 'user');
              quill.setSelection(ins + yankReg.length - 1, 0, 'user');
            }
          }
          clearPending();
          break;
        case 'P':
          if (yankReg) {
            if (yankLinewise) {
              const b = lineBounds(text, idx);
              const payload = yankReg.endsWith('\n') ? yankReg : yankReg + '\n';
              quill.insertText(b.start, payload, 'user');
              quill.setSelection(b.start, 0, 'user');
            } else {
              quill.insertText(idx, yankReg, 'user');
              quill.setSelection(idx + yankReg.length - 1, 0, 'user');
            }
          }
          clearPending();
          break;
        case 'J': {
          const b = lineBounds(text, idx);
          if (b.end < maxEditableIdx(text)) {
            quill.deleteText(b.end, 1, 'user');
            quill.insertText(b.end, ' ', 'user');
            quill.setSelection(b.end, 0, 'user');
          }
          clearPending();
          break;
        }
        case 'u':
          quill.history.undo();
          clearPending();
          break;
        case '/': {
          const findBar = shell.querySelector('[data-find-bar]');
          const qInput = findBar ? findBar.querySelector('[data-find-query]') : null;
          if (findBar && qInput) {
            findBar.classList.remove('hidden');
            qInput.focus();
            qInput.select();
          }
          clearPending();
          break;
        }
        case ':':
          openCommandBar();
          clearPending();
          break;
        default:
          clearPending();
      }
    });

    updateUI();
  }

  document.addEventListener('DOMContentLoaded', () => initQuillEditors(document));
  document.body.addEventListener('htmx:afterSwap', evt => initQuillEditors(evt.target));
})();
