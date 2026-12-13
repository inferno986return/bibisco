// Bibis-go Writing Tips: Tabs, Save the Cat! Beat Word-Count Calculator, and 78-Card Tarot Story Oracle
(function () {
  'use strict';

  // --- 1. Writer's Encyclopaedia Navigation, Full-Text Search & Hash Persistence ---
  function initTipsTabs() {
    const navRoot = document.querySelector('[data-tips-tabs]');
    if (!navRoot) return;
    const buttons = Array.from(navRoot.querySelectorAll('[data-tips-tab]'));
    const panels = Array.from(document.querySelectorAll('[data-tips-panel]'));
    const panelMap = {};
    const panelText = {};
    panels.forEach(function (p) {
      const id = p.dataset.tipsPanel;
      panelMap[id] = p;
      panelText[id] = (p.textContent || '').toLowerCase();
    });

    const prevBtn = document.getElementById('enc-prev-btn');
    const nextBtn = document.getElementById('enc-next-btn');
    const posLabel = document.getElementById('enc-pager-pos');
    let currentTab = buttons.length ? buttons[0].dataset.tipsTab : 'psychology';

    function updatePager(tabId) {
      const idx = buttons.findIndex(function (b) { return b.dataset.tipsTab === tabId; });
      if (posLabel && idx >= 0) {
        posLabel.textContent = (idx + 1) + ' / ' + buttons.length;
      }
      if (prevBtn) {
        if (idx > 0) {
          prevBtn.disabled = false;
          prevBtn.dataset.jumpTarget = buttons[idx - 1].dataset.tipsTab;
          prevBtn.textContent = '← ' + (buttons[idx - 1].dataset.encLabel || buttons[idx - 1].textContent.trim());
        } else {
          prevBtn.disabled = true;
          prevBtn.textContent = '←';
        }
      }
      if (nextBtn) {
        if (idx >= 0 && idx < buttons.length - 1) {
          nextBtn.disabled = false;
          nextBtn.dataset.jumpTarget = buttons[idx + 1].dataset.tipsTab;
          nextBtn.textContent = (buttons[idx + 1].dataset.encLabel || buttons[idx + 1].textContent.trim()) + ' →';
        } else {
          nextBtn.disabled = true;
          nextBtn.textContent = '→';
        }
      }
    }

    function activate(tabId, updateHash, scrollTop) {
      let matchedBtn = null;
      buttons.forEach(function (btn) {
        const on = btn.dataset.tipsTab === tabId;
        btn.classList.toggle('active', on);
        btn.setAttribute('aria-selected', on ? 'true' : 'false');
        if (on) matchedBtn = btn;
      });
      if (!matchedBtn && buttons.length) {
        tabId = buttons[0].dataset.tipsTab;
        matchedBtn = buttons[0];
        matchedBtn.classList.add('active');
        matchedBtn.setAttribute('aria-selected', 'true');
      }
      if (matchedBtn) {
        const cat = matchedBtn.closest('details.enc-cat');
        if (cat) cat.open = true;
      }
      currentTab = tabId;
      panels.forEach(function (p) {
        const show = p.dataset.tipsPanel === tabId;
        p.classList.toggle('hidden', !show);
        p.hidden = !show;
      });
      updatePager(tabId);
      if (updateHash && window.history && window.history.replaceState) {
        window.history.replaceState(null, '', '#' + tabId);
      }
      if (scrollTop) {
        const content = document.querySelector('.encyclopaedia-content');
        if (content && content.scrollIntoView) {
          content.scrollIntoView({ behavior: 'smooth', block: 'start' });
        }
      }
    }

    buttons.forEach(function (btn) {
      btn.dataset.encLabel = btn.textContent.trim();
      btn.addEventListener('click', function () {
        activate(btn.dataset.tipsTab, true, true);
      });
    });

    if (prevBtn) {
      prevBtn.addEventListener('click', function () {
        if (prevBtn.dataset.jumpTarget) activate(prevBtn.dataset.jumpTarget, true, true);
      });
    }
    if (nextBtn) {
      nextBtn.addEventListener('click', function () {
        if (nextBtn.dataset.jumpTarget) activate(nextBtn.dataset.jumpTarget, true, true);
      });
    }

    document.addEventListener('click', function (e) {
      const link = e.target.closest('[data-tips-jump]');
      if (!link) return;
      e.preventDefault();
      activate(link.dataset.tipsJump, true, true);
    });

    // Live full-text search across every article in the Encyclopaedia
    const searchInput = document.getElementById('enc-search');
    const clearBtn = document.getElementById('enc-search-clear');
    const statusEl = document.getElementById('enc-search-status');
    const categories = Array.from(navRoot.querySelectorAll('details.enc-cat'));

    function runSearch() {
      const q = (searchInput ? searchInput.value : '').trim().toLowerCase();
      if (clearBtn) clearBtn.classList.toggle('hidden', !q);
      let matchedCount = 0;
      let firstMatchId = null;

      buttons.forEach(function (btn) {
        const id = btn.dataset.tipsTab;
        const label = (btn.dataset.encLabel || '').toLowerCase();
        const body = panelText[id] || '';
        const oldBadge = btn.querySelector('.enc-match-badge');
        if (oldBadge) oldBadge.remove();

        if (!q) {
          btn.classList.remove('hidden');
          matchedCount++;
          return;
        }
        const inTitle = label.indexOf(q) >= 0;
        let hits = 0;
        let pos = 0;
        while ((pos = body.indexOf(q, pos)) >= 0) {
          hits++;
          pos += q.length;
        }
        const matched = inTitle || hits > 0;
        btn.classList.toggle('hidden', !matched);
        if (matched) {
          matchedCount++;
          if (!firstMatchId) firstMatchId = id;
          if (hits > 0) {
            const b = document.createElement('span');
            b.className = 'enc-match-badge';
            b.textContent = String(hits);
            btn.appendChild(b);
          }
        }
      });

      categories.forEach(function (cat) {
        const anyVisible = Array.from(cat.querySelectorAll('[data-tips-tab]')).some(function (b) {
          return !b.classList.contains('hidden');
        });
        cat.classList.toggle('hidden', !anyVisible);
        if (q && anyVisible) cat.open = true;
      });

      if (statusEl) {
        statusEl.textContent = q
          ? (matchedCount === 1 ? '1 matching article' : matchedCount + ' matching articles')
          : buttons.length + ' articles across ' + categories.length + ' categories';
      }
      if (q && firstMatchId && panelMap[currentTab] && buttons.find(function (b) { return b.dataset.tipsTab === currentTab && b.classList.contains('hidden'); })) {
        activate(firstMatchId, false, false);
      }
    }

    if (searchInput) {
      searchInput.addEventListener('input', runSearch);
      searchInput.addEventListener('keydown', function (e) {
        if (e.key === 'Enter') {
          const firstVisible = buttons.find(function (b) { return !b.classList.contains('hidden'); });
          if (firstVisible) activate(firstVisible.dataset.tipsTab, true, true);
        } else if (e.key === 'Escape') {
          searchInput.value = '';
          runSearch();
        }
      });
    }
    if (clearBtn) {
      clearBtn.addEventListener('click', function () {
        if (searchInput) {
          searchInput.value = '';
          searchInput.focus();
        }
        runSearch();
      });
    }

    window.addEventListener('hashchange', function () {
      const h = (window.location.hash || '').replace(/^#/, '');
      if (h) activate(h, false, false);
    });

    const initialHash = (window.location.hash || '').replace(/^#/, '');
    activate(initialHash || 'psychology', false, false);
    runSearch();
  }

  // --- 2. Save the Cat! Interactive Word-Count Calculator ---
  function initBeatCalculator() {
    const input = document.getElementById('stc-target-words');
    if (!input) return;
    const cells = Array.from(document.querySelectorAll('[data-beat-pct]'));

    function fmt(n) {
      return Math.round(n).toLocaleString();
    }

    function recalc() {
      const total = Math.max(1000, parseInt(input.value, 10) || 80000);
      cells.forEach(function (cell) {
        const spec = cell.dataset.beatPct || '';
        if (spec.indexOf('-') >= 0) {
          const parts = spec.split('-').map(Number);
          cell.textContent = fmt(total * parts[0] / 100) + ' – ' + fmt(total * parts[1] / 100) + ' words';
        } else {
          const pct = Number(spec);
          cell.textContent = '~' + fmt(total * pct / 100) + ' words';
        }
      });
    }

    input.addEventListener('input', recalc);
    document.querySelectorAll('[data-stc-preset]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        input.value = btn.dataset.stcPreset;
        recalc();
      });
    });
    recalc();
  }

  // --- 2b. Save the Cat! Character vs. Villain Genre Perspective Builder ---
  const STC_LENSES = {
    monster: {
      name: 'Monster in the House',
      heroView: 'Feels trapped indoors with a dangerous predator, knowing they can only survive by facing whatever mistake let the threat inside.',
      villainView: 'Sees themselves as defending their turf, keeping order, or collecting a debt that someone’s carelessness invited.',
      blindSpot: 'Treats the threat as purely monstrous, missing the human crack or shared mistake keeping the doors shut.'
    },
    fleece: {
      name: 'Golden Fleece',
      heroView: 'Sees themselves on a long road with a scrappy crew chasing a prize that will finally prove their worth.',
      villainView: 'Believes they are on a rightful mission to claim or guard the exact same prize, and views the hero as a meddling thief.',
      blindSpot: 'Fixates on the trophy while missing how the road itself is changing them and their friends.'
    },
    bottle: {
      name: 'Out of the Bottle',
      heroView: 'Got handed a weird windfall, curse, or magical shortcut and is scrambling to handle the fallout before time runs out.',
      villainView: 'Thinks they alone deserve to hold that power, or treats the hero’s luck as cheating that needs punishing.',
      blindSpot: 'Hopes luck, magic, or a clever loophole will fix a personal mess that actually takes honest growth.'
    },
    dude: {
      name: 'Dude with a Problem',
      heroView: 'An ordinary person blindsided by a bad day, improvising desperately just to keep loved ones safe.',
      villainView: 'Executing a carefully built plan—and getting furious at a lucky amateur who refuses to stay down.',
      blindSpot: 'Underestimates how much nerve and cunning they will need once simply surviving isn’t enough.'
    },
    rites: {
      name: 'Rites of Passage',
      heroView: 'Stuck in a painful life change (grief, growing up, exile) and trying all the wrong ways to cope before finding peace.',
      villainView: 'Refuses to accept loss or change, using bitterness, nostalgia, or control to freeze the world in place.',
      blindSpot: 'Blames an outside rival for all their pain when half the fight is their own refusal to grieve or move on.'
    },
    buddy: {
      name: 'Buddy Love',
      heroView: 'Feels incomplete alone and keeps getting pulled toward a counterpart who holds the exact thing they lack.',
      villainView: 'Treats their obsession, rivalry, or clingy loyalty as a grand bond (“nobody else really understands you”).',
      blindSpot: 'Hangs onto pride or old bruises that push away a real ally—or blind them to a toxic mirror.'
    },
    whydunit: {
      name: 'Whydunit',
      heroView: 'An investigator peeling back polite lies to dig up a nasty secret buried under respectable society.',
      villainView: 'A careful strategist protecting a fragile order, convinced the raw truth would hurt more people than the cover-up.',
      blindSpot: 'Assumes digging up the facts will stay tidy, right up until the trail points at someone they care about.'
    },
    fool: {
      name: 'Fool Triumphant',
      heroView: 'An underestimated outsider whose blunt honesty or wit quietly shows up a pompous establishment.',
      villainView: 'A once-mocked underdog who finally grabbed power and swears nobody will ever laugh at them again (think Haman or Iago).',
      blindSpot: 'Writes off the rival’s skill too soon—or starts acting just like the snobs they wanted to beat.'
    },
    institutionalized: {
      name: 'Institutionalized',
      heroView: 'Caught inside a powerful family, firm, or creed, deciding whether to fit in, fix it, burn it down, or walk away.',
      villainView: 'Loyal guardian keeping the institution alive at all costs (“the family comes first, no matter what”).',
      blindSpot: 'Finds it hard to tell where the group’s rules end and their own conscience begins.'
    },
    superhero: {
      name: 'Superhero',
      heroView: 'Carrying a rare gift or heavy duty, misunderstood by ordinary folk while facing a rival built to match them.',
      villainView: 'Genuinely thinks they are the misunderstood visionary brave enough to make “hard choices” nobody else can stomach.',
      blindSpot: 'Assumes only they can carry the weight alone, which breeds loneliness and hubris.'
    }
  };

  function initStcPerspectiveBuilder() {
    const heroSel = document.getElementById('stc-hero-genre');
    const villainSel = document.getElementById('stc-villain-genre');
    const outEl = document.getElementById('stc-lens-output');
    const copyBtn = document.getElementById('stc-lens-copy-btn');
    if (!heroSel || !villainSel || !outEl) return;

    let lastText = '';

    function render() {
      const h = STC_LENSES[heroSel.value] || STC_LENSES.dude;
      const v = STC_LENSES[villainSel.value] || STC_LENSES.superhero;
      const sameGenre = heroSel.value === villainSel.value;
      const clash = sameGenre
        ? 'Mirror Clash: Both characters think they are the lead of the exact same "' + h.name + '" story, turning the antagonist into a dark glimpse of who the hero could become.'
        : 'Cross-Genre Clash: Your protagonist plays by "' + h.name + '" rules while your antagonist runs on "' + v.name + '" logic. They collide naturally in every scene without either side having to act daft.';

      outEl.innerHTML =
        '<div style="margin-bottom:0.5rem;"><strong>Hero’s Lens (' + escapeHTML(h.name) + '):</strong> ' + escapeHTML(h.heroView) + '</div>' +
        '<div style="margin-bottom:0.5rem;"><strong>Villain / Rival POV Lens (' + escapeHTML(v.name) + '):</strong> ' + escapeHTML(v.villainView) + '</div>' +
        '<div style="margin-bottom:0.5rem;"><strong>Why They Collide:</strong> ' + escapeHTML(clash) + '</div>' +
        '<div style="font-size:0.84rem;color:var(--text-muted);"><strong>Hero Blind Spot:</strong> ' + escapeHTML(h.blindSpot) + '<br><strong>Villain Blind Spot:</strong> ' + escapeHTML(v.blindSpot) + '</div>';

      lastText = [
        '=== Save the Cat! Character Perspective Clash ===',
        'Hero Genre (' + h.name + '): ' + h.heroView,
        'Villain / Rival Genre (' + v.name + '): ' + v.villainView,
        'Collision: ' + clash,
        'Hero Blind Spot: ' + h.blindSpot,
        'Villain Blind Spot: ' + v.blindSpot
      ].join('\n');
    }

    heroSel.addEventListener('change', render);
    villainSel.addEventListener('change', render);
    if (copyBtn) {
      copyBtn.addEventListener('click', function () {
        if (!lastText) return;
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(lastText).then(function () {
            if (window.BibisgoToast) window.BibisgoToast('Perspective clash copied to clipboard');
          });
        } else {
          window.prompt('Copy perspective clash:', lastText);
        }
      });
    }
    render();
  }

  // --- 3. Complete 78-Card Rider-Waite-Smith Tarot Deck for Story Situations ---
  const MAJOR_ARCANA = [
    ['0', 'The Fool', 'Major', 'A reckless leap into the unknown, naive optimism, or an unscripted new beginning.', 'Paralysing fear of risk, foolish overconfidence, or ignoring an obvious warning sign.', 'What reckless step changes your character’s life before they realise the stakes?'],
    ['I', 'The Magician', 'Major', 'Resourcefulness, mastery of craft, persuasive charm, and turning intent into reality.', 'Charlatanry, sleight of hand, misused talent, or a plan built on bluffing.', 'What tool or skill does the character already possess—and could it be turned to deception?'],
    ['II', 'The High Priestess', 'Major', 'Hidden knowledge, silence, intuition, and secrets guarded behind a veil.', 'A buried truth leaking out, repressed instincts, or dangerous surface-level assumptions.', 'What secret is someone keeping silently in the room right now?'],
    ['III', 'The Empress', 'Major', 'Abundance, nurture, creative flourishing, sensory luxury, and fierce protection.', 'Smothering control, creative stagnation, neglect, or jealousy over what grows.', 'Who or what is the character fiercely trying to protect or bring to life?'],
    ['IV', 'The Emperor', 'Major', 'Authority, structure, order, iron discipline, and strategic dominion.', 'Tyranny, rigid bureaucracy, fragile control, or an authority figure losing grip.', 'What law, institution, or father-figure stands directly in the protagonist’s way?'],
    ['V', 'The Hierophant', 'Major', 'Tradition, orthodoxy, mentorship, sacred vows, and community norms.', 'Dogma, hypocrisy inside an institution, or breaking a taboo to do what is right.', 'Which sacred rule or social expectation must be obeyed—or shattered?'],
    ['VI', 'The Lovers', 'Major', 'Deep alignment, partnership, temptation, and an irreversible moral crossroads.', 'Divided loyalties, betrayal of values, or an attraction that destroys a mission.', 'What choice forces the character to decide who they truly are and who they stand with?'],
    ['VII', 'The Chariot', 'Major', 'Triumphant momentum, willpower, conquering opposing forces through focus.', 'Losing the reins, collateral damage from blind ambition, or stalled progress.', 'Which two rival impulses must the character harness before their plan careens off course?'],
    ['VIII', 'Strength', 'Major', 'Quiet courage, compassion taming the beast, endurance without brute force.', 'Self-doubt, snapping under pressure, or letting raw impulse overpower restraint.', 'Where would gentle persistence succeed where violence or anger would fail?'],
    ['IX', 'The Hermit', 'Major', 'Solitary truth-seeking, wise withdrawal, an isolated mentor holding a lantern.', 'Bitter isolation, refusing help, or hiding from responsibility in the dark.', 'What uncomfortable truth can only be discovered alone, far from allies?'],
    ['X', 'Wheel of Fortune', 'Major', 'Sudden twist of fate, reversal of fortune (Peripeteia), an unexpected lucky or unlucky break.', 'A downward spiral, resisting inevitable change, or an old debt circling back.', 'What outside twist turns the winner into the underdog (or vice versa) overnight?'],
    ['XI', 'Justice', 'Major', 'Accountability, truth weighed in the open, contracts honoured, karma delivered.', 'A rigged verdict, cover-up, unfair scapegoat, or a character dodging consequences.', 'What past deed finally demands a fair—or brutally ironic—reckoning?'],
    ['XII', 'The Hanged Man', 'Major', 'Voluntary sacrifice, seeing the problem upside-down, waiting in strategic suspension.', 'Pointless martyrdom, stubborn paralysis, or refusing to let go of a dead strategy.', 'What must the character surrender in order to see the situation from a new angle?'],
    ['XIII', 'Death', 'Major', 'Necessary ending, shedding an old identity, irreversible transformation clearing the ground.', 'Clinging to a dead era, fear of grief, or half-measures that prolong decay.', 'What chapter, alliance, or version of the protagonist must die so the story can move on?'],
    ['XIV', 'Temperance', 'Major', 'Alchemy, patience, blending incompatible worlds or factions into fragile harmony.', 'Volatility, excess, warring factions refusing compromise, or impatient rushing.', 'Which two clashing characters or ideas must somehow be blended to survive?'],
    ['XV', 'The Devil', 'Major', 'Temptation, obsession, golden chains, a Faustian bargain, or shadow desire.', 'Breaking free of an addiction or manipulator, exposing a blackmail hook.', 'What chain is the character secretly choosing to wear because it feels safe or tempting?'],
    ['XVI', 'The Tower', 'Major', 'Sudden catastrophe, false foundations blown apart, shocking revelation.', 'A narrowly averted disaster, slow internal rot, or trying to rebuild on cracked ground.', 'What illusion or safe haven collapses in a single devastating scene?'],
    ['XVII', 'The Star', 'Major', 'Quiet hope after ruin, healing, guiding vision, unexpected grace.', 'Cynicism, burnout, losing faith in the mission right before the dawn.', 'After the darkest moment, what fragile sign gives the hero a reason to keep going?'],
    ['XVIII', 'The Moon', 'Major', 'Illusion, paranoia, half-truths, dreams, unreliable narrators, shadows on the road.', 'Gaslighting exposed, confusion clearing, or repressed fears surfacing in daylight.', 'What looks certain in the moonlight—yet is actually a trick, mirage, or trap?'],
    ['XIX', 'The Sun', 'Major', 'Clarity, public triumph, warmth, joy, secrets brought cleanly into daylight.', 'Temporary eclipse, hubris in victory, or an overly rosy view hiding a snag.', 'What moment of unmistakable clarity or celebration raises the stakes for what comes next?'],
    ['XX', 'Judgement', 'Major', 'Awakening, a higher calling, resurrection of the past, final reckoning.', 'Crushing self-criticism, ignoring the call, or running from an old summons.', 'What voice or event from the past calls the character to rise into their final role?'],
    ['XXI', 'The World', 'Major', 'Completion, wholeness, earned mastery, closing the loop on a grand journey.', 'An unfinished loose end, fear of crossing the finish line, or a hollow victory.', 'What does true completion look like—and what small loose thread still lingers?']
  ];

  const MINOR_SUITS = [
    {
      suit: 'Wands',
      domain: 'Ambition, Action, Conflict & Fire',
      ranks: [
        ['Ace', 'A sudden spark of ambition, daring venture, or call to action.', 'A false start, creative block, or reckless impulse that fizzles.', 'What daring new goal ignites the scene?'],
        ['Two', 'Strategic planning from a high vantage, weighing two bold paths.', 'Analysis paralysis, playing it too safe, or underestimating a rival.', 'Which safe comfort must be left behind to expand?'],
        ['Three', 'Ships sent out; waiting for distant plans or allies to arrive.', 'Delays abroad, supply lines cut, or foresight betrayed by surprises.', 'What consequence of an earlier gamble finally arrives on the horizon?'],
        ['Four', 'Brief celebration, truce, homecoming, or milestone before the next storm.', 'Tension beneath the party, an uninvited guest, or an interrupted feast.', 'What celebration is hiding an approaching threat?'],
        ['Five', 'Chaotic clash of egos, noisy rivalry, everyone talking over each other.', 'Suppressing genuine conflict, backstage sabotage, or turning chaos into teamwork.', 'How does petty competition derail a vital objective?'],
        ['Six', 'Public victory, applause, recognition, riding high on reputation.', 'Fragile pride, whispers of envy, or a triumph built on someone else’s labour.', 'Who resents the protagonist’s moment in the spotlight?'],
        ['Seven', 'Holding the high ground against overwhelming odds; defiant defence.', 'Exhaustion, giving ground, or realising the fight isn’t worth the cost.', 'How does your character defend their position when outnumbered?'],
        ['Eight', 'Rapid acceleration, urgent messages, events colliding at breakneck speed.', 'Miscommunication, panicked haste, or a crucial letter arriving too late.', 'What sudden news forces everyone to react without time to think?'],
        ['Nine', 'Battle-scarred vigilance; one last stand despite exhaustion and suspicion.', 'Paranoia, refusing reinforcements, or collapsing just short of victory.', 'What old wound makes the character distrust even a genuine ally?'],
        ['Ten', 'Crushing burden of responsibility; carrying everyone else’s weight alone.', 'Dropping the load, delegating at last, or cracking under quiet martyrdom.', 'Which obligation is quietly breaking the character’s back?'],
        ['Page', 'Eager messenger, enthusiastic rookie, or exciting rumour sparking adventure.', 'Gossip, hot-headed amateur mistake, or unreliable scout.', 'What impatient newcomer brings a rumour that shakes the status quo?'],
        ['Knight', 'Dashing, impulsive charge into danger; fearless energy and drama.', 'Reckless arrogance, scorched-earth impatience, or abandoning a promise.', 'Who charges into the room and escalates the situation immediately?'],
        ['Queen', 'Magnetic confidence, fierce warmth, creative leadership that commands attention.', 'Jealous rivalry, domineering charm, or burning out behind a bright smile.', 'How does a charismatic ally or rival steal focus in this scene?'],
        ['King', 'Visionary boldness, natural commander rallying people to a grand cause.', 'Ruthless ego, impatient autocrat, or grand vision ignoring human cost.', 'What bold leader demands loyalty—and at what price?']
      ]
    },
    {
      suit: 'Cups',
      domain: 'Emotion, Relationships, Secrets & Water',
      ranks: [
        ['Ace', 'An overflowing new bond, sudden empathy, forgiveness, or inspiration.', 'Guarded heart, emotional repression, or love offered at the wrong moment.', 'What unexpected moment of tenderness or vulnerability shifts the dynamic?'],
        ['Two', 'Mutual trust, pact of equals, romantic or platonic alliance sealed.', 'A subtle fracture in trust, misread intentions, or an uneven bargain.', 'What private agreement binds two characters together?'],
        ['Three', 'Camaraderie, found family, shared toast, loyal circle celebrating.', 'Third-wheel tension, gossip inside the circle, or overindulgence.', 'Which friend in the group knows more than they’re letting on?'],
        ['Four', 'Apathy, disillusionment, ignoring an obvious opportunity right in front of them.', 'Snapping out of a rut, noticing a subtle lifeline at the last second.', 'What gift or warning is the character too jaded to notice?'],
        ['Five', 'Grief over spilled cups; fixating on loss while overlooking what remains.', 'Acceptance, turning around to see the two cups still standing.', 'What regret blinds the character to the ally still standing beside them?'],
        ['Six', 'Nostalgia, childhood memory, an old flame or relic returning.', 'Living in the past, rose-tinted memory colliding with harsh reality.', 'What person or object from the character’s past walks back into their life?'],
        ['Seven', 'Dazzling choices, wishful thinking, illusions hiding one real prize among traps.', 'Sobering clarity, cutting through fantasy to pick one concrete goal.', 'Which tempting option is a mirage—and which unglamorous one is real?'],
        ['Eight', 'Quietly walking away from something that looks good on paper to seek deeper truth.', 'Fear of leaving a hollow comfort, or returning to unfinished business.', 'What comfortable life or relationship must the character abandon tonight?'],
        ['Nine', 'Smug satisfaction, a wish granted, decadent comfort.', 'Hollow victory, greed, or discovering the granted wish came with fine print.', 'What happens right after the character gets what they thought they wanted?'],
        ['Ten', 'Warm domestic harmony, peace earned, belonging and shared joy.', 'Cracks behind the picture-perfect facade, unspoken family tension.', 'What ideal of home or peace is the character fighting to protect?'],
        ['Page', 'Sensitive dreamer, heartfelt apology, poetic clue, or shy admirer.', 'Emotional immaturity, wounded sulking, or naive infatuation.', 'What unexpected confession or gentle gesture changes someone’s mind?'],
        ['Knight', 'Romantic idealist, chivalrous quest, sweeping gesture of devotion.', 'Moody escapism, love-bombing, or chasing a fantasy instead of a person.', 'Who arrives with an offer that sounds almost too good to be true?'],
        ['Queen', 'Deep empathy, psychic-like perception of others’ motives, calm sanctuary.', 'Emotional manipulation, absorbing everyone’s pain, or martyr guilt.', 'Who quietly reads the hidden feelings in the room without saying a word?'],
        ['King', 'Emotional mastery, wise diplomat staying calm in a roaring storm.', 'Cold detachment, quiet coercion, or hidden tempest behind a placid mask.', 'How does calm diplomacy defuse—or subtly steer—a heated confrontation?']
      ]
    },
    {
      suit: 'Swords',
      domain: 'Intellect, Truth, Strategy & Air',
      ranks: [
        ['Ace', 'Razor-sharp breakthrough, undeniable truth, decisive verdict cutting through fog.', 'Blurred facts, cruel honesty used as a weapon, or a flawed assumption.', 'What blunt truth slices through every excuse in the scene?'],
        ['Two', 'Blindfolded stalemate; refusing to look at two painful options.', 'Information overload, forced tie-breaker, or removing the blindfold at last.', 'What unpleasant fact is the character deliberately refusing to see?'],
        ['Three', 'Sharp heartbreak, betrayal, painful revelation that cannot be unheard.', 'Beginning to heal, suppressing grief, or forgiving a bitter wound.', 'What three-word truth breaks a character’s heart right here?'],
        ['Four', 'Temporary ceasefire, sanctuary, quiet recovery to sharpen the mind.', 'Restlessness, burnout, or an enemy striking while the guard is down.', 'During a rare moment of quiet, what thought refuses to let the hero sleep?'],
        ['Five', 'Hollow victory won by dirty tricks; winning the argument, losing the ally.', 'Cutting losses, walking away from a rigged fight, or revenge festering.', 'What victory costs the character their honour or their closest friend?'],
        ['Six', 'Sombre ferry crossing away from danger toward an uncertain shore.', 'Emotional baggage weighing down the boat, or forced back to the storm.', 'What must be left behind to escape safely to new territory?'],
        ['Seven', 'Stealth, heist, clever deception, slipping away with stolen secrets.', 'Caught red-handed, conscience kicking in, or outsmarted by a counter-bluff.', 'Who is sneaking around behind everyone’s back—and what did they take?'],
        ['Eight', 'Trapped by self-imposed rules, fear, or clever framing—though escape is closer than it looks.', 'Seeing the loose blindfold, reclaiming agency, stepping out of the cage.', 'Which restriction is real, and which exists only inside the character’s head?'],
        ['Nine', '3 a.m. dread, guilt, nightmare, spiralling worst-case scenarios.', 'Confiding a secret fear, realising the monster in the dark is smaller by daylight.', 'What guilt or fear keeps the character wide awake before dawn?'],
        ['Ten', 'Rock bottom, total betrayal or defeat—yet the dawn is already rising behind it.', 'Refusing to admit defeat, slow recovery from a catastrophic blow.', 'When the absolute worst happens, what tiny sliver of dawn remains?'],
        ['Page', 'Sharp-eyed spy, curious detective, blunt questioner digging up dirt.', 'Cynical gossip, reckless snooping, or jumping to a false accusation.', 'What sharp question exposes a hole in someone’s alibi?'],
        ['Knight', 'Fierce debater, relentless investigator charging straight at the truth.', 'Tunnel vision, verbal cruelty, or acting before checking the facts.', 'Whose blunt confrontation shatters polite silence?'],
        ['Queen', 'Clear-eyed realist, razor wit, iron boundaries forged by past loss.', 'Icy bitterness, cynical distance, or cutting off an innocent ally.', 'Who sees straight through the flattery and demands cold evidence?'],
        ['King', 'Cool strategist, impartial judge, master of logic, law, and precedent.', 'Cold authoritarianism, weaponised logic, or corrupt intelligence.', 'What brilliant, unsentimental mind is playing three moves ahead?']
      ]
    },
    {
      suit: 'Pentacles',
      domain: 'Resources, Worldbuilding, Craft & Earth',
      ranks: [
        ['Ace', 'Tangible opportunity, inheritance, key artefact, or solid foothold.', 'Missed windfall, bribe with strings attached, or shaky funding.', 'What concrete object, coin, or deed changes hands and alters the plot?'],
        ['Two', 'Juggling two urgent jobs, identities, or loyalties on shifting seas.', 'Dropping a crucial ball, overcommitted double life unravelling.', 'Which two competing responsibilities collide at the worst moment?'],
        ['Three', 'Skilled collaboration, craftspeople pooling different talents to build something lasting.', 'Clashing egos on a team, sloppy shortcuts, or underappreciated labour.', 'Which unlikely specialist must be recruited to pull off the plan?'],
        ['Four', 'Hoarding, defensive possessiveness, clinging tightly to status or treasure.', 'Loosening the grip, generosity unlocking an ally, or losing what was hoarded.', 'What treasure, title, or secret is someone guarding too tightly?'],
        ['Five', 'Hardship out in the cold, exile, poverty—passing right by a lit window of help.', 'Finding unexpected sanctuary, swallowing pride to ask for shelter.', 'When stripped of money and status, who still opens the door?'],
        ['Six', 'Patronage, charity, power imbalance between giver and debtor.', 'Strings-attached loan, extortion disguised as generosity, or unpaid debt called in.', 'Who holds the purse strings—and what quiet favour do they expect in return?'],
        ['Seven', 'Long-term investment paused for review; wondering if the slow grind will pay off.', 'Impatience ruining a slow plan, or realising it’s time to pivot crops.', 'Is this slow plan actually bearing fruit, or is the character wasting precious time?'],
        ['Eight', 'Dedicated apprenticeship, obsessive craftsmanship, mastering a vital skill.', 'Tedious perfectionism, cutting corners, or losing sight of why the work matters.', 'What painstaking preparation quietly pays off later in the novel?'],
        ['Nine', 'Self-sufficient elegance, hard-won independence, enjoying a curated sanctuary.', 'Golden cage, lonely privilege, or a sudden threat to hard-earned security.', 'What independent haven or status is suddenly put at risk?'],
        ['Ten', 'Dynasty, generational legacy, ancestral house, enduring wealth and secrets.', 'Inheritance feud, crumbling estate, or dark skeletons in the family vault.', 'What family legacy or old bloodline secret shapes the present crisis?'],
        ['Page', 'Diligent apprentice, practical clue, tangible scholarship, or careful planner.', 'Distracted slacker, impractical dream, or overlooking a mundane detail.', 'What small, ordinary physical clue reveals the bigger mystery?'],
        ['Knight', 'Dogged, methodical persistence; slow, unshakable loyalty that finishes the job.', 'Stubborn inflexibility, tedious rut, or refusing to adapt to a crisis.', 'Who quietly keeps grinding forward long after flashier heroes quit?'],
        ['Queen', 'Grounded hospitality, practical wisdom, caretaker of home and wealth.', 'Overprotective materialism, smothering routine, or neglecting oneself for others.', 'Who keeps the world running behind the scenes—and what happens if they stop?'],
        ['King', 'Master builder, magnate, steady protector of an empire or guild.', 'Stubborn greed, corruption of wealth, or treating people like balance sheets.', 'What powerful patron or mogul controls the resources the hero needs?']
      ]
    }
  ];

  const TAROT_DECK = [];
  MAJOR_ARCANA.forEach(function (c) {
    TAROT_DECK.push({ num: c[0], name: c[1], suit: c[2], group: 'major', upright: c[3], reversed: c[4], prompt: c[5] });
  });
  MINOR_SUITS.forEach(function (s) {
    s.ranks.forEach(function (r, idx) {
      const isCourt = idx >= 10;
      TAROT_DECK.push({
        num: r[0],
        name: r[0] + ' of ' + s.suit,
        suit: s.suit,
        group: isCourt ? 'court' : 'minor',
        upright: r[1],
        reversed: r[2],
        prompt: r[3]
      });
    });
  });

  const SPREADS = {
    '1': {
      name: '1-Card Story Spark',
      slots: ['Twist / Complication']
    },
    '3': {
      name: '3-Card Scene Engine',
      slots: ['1. Status Quo / Setup', '2. Obstacle / Complication', '3. Turning Point / Fallout']
    },
    '4': {
      name: '4-Card Character Dilemma',
      slots: ['1. Conscious Desire', '2. Hidden Fear / Blind Spot', '3. Temptation / Pressure', '4. Inevitable Cost']
    },
    '5': {
      name: '5-Card Situation Cross',
      slots: ['1. Core Situation', '2. Crossing Force', '3. Hidden Root Cause', '4. Unexpected Aid or Tool', '5. Likely Outcome']
    }
  };

  function suitIcon(suit) {
    switch (suit) {
      case 'Major': return '✨';
      case 'Wands': return '🔥';
      case 'Cups': return '💧';
      case 'Swords': return '⚔️';
      case 'Pentacles': return '🪙';
      default: return '🃏';
    }
  }

  function initTarotOracle() {
    const drawBtn = document.getElementById('tarot-draw-btn');
    const copyBtn = document.getElementById('tarot-copy-btn');
    const spreadSel = document.getElementById('tarot-spread');
    const filterSel = document.getElementById('tarot-deck-filter');
    const revChk = document.getElementById('tarot-reversals');
    const outEl = document.getElementById('tarot-spread-output');
    const refBody = document.getElementById('tarot-ref-body');
    const refSearch = document.getElementById('tarot-ref-search');
    const refSuit = document.getElementById('tarot-ref-suit');
    if (!drawBtn || !outEl) return;

    let lastReadingText = '';

    function drawSpread() {
      const spread = SPREADS[spreadSel.value] || SPREADS['3'];
      const filter = filterSel.value || 'all';
      const allowRev = !!(revChk && revChk.checked);

      let pool = TAROT_DECK.slice();
      if (filter === 'major') pool = pool.filter(c => c.group === 'major');
      else if (filter === 'court') pool = pool.filter(c => c.group === 'court');
      else if (filter === 'minor') pool = pool.filter(c => c.group !== 'major');

      // Fisher-Yates shuffle
      for (let i = pool.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        const tmp = pool[i];
        pool[i] = pool[j];
        pool[j] = tmp;
      }

      const drawn = pool.slice(0, spread.slots.length);
      outEl.innerHTML = '';
      const lines = ['=== ' + spread.name + ' ==='];

      drawn.forEach(function (card, idx) {
        const reversed = allowRev && Math.random() < 0.38;
        const slotName = spread.slots[idx];
        const meaning = reversed ? card.reversed : card.upright;

        lines.push(slotName + ': ' + card.name + (reversed ? ' (Reversed)' : ' (Upright)'));
        lines.push('  Situation: ' + meaning);
        lines.push('  Prompt: ' + card.prompt);

        const el = document.createElement('div');
        el.className = 'tarot-card' + (reversed ? ' tarot-reversed' : '');
        el.innerHTML =
          '<div class="tarot-slot">' + escapeHTML(slotName) + '</div>' +
          '<div class="tarot-head">' +
            '<span class="tarot-icon">' + suitIcon(card.suit) + '</span>' +
            '<div>' +
              '<div class="tarot-name">' + escapeHTML(card.name) + '</div>' +
              '<div class="tarot-meta">' + escapeHTML(card.suit) + ' · ' + (reversed ? '🔄 Reversed (Shadow / Twist)' : '⬆️ Upright') + '</div>' +
            '</div>' +
          '</div>' +
          '<p class="tarot-meaning">' + escapeHTML(meaning) + '</p>' +
          '<div class="tarot-prompt"><strong>Story Prompt:</strong> ' + escapeHTML(card.prompt) + '</div>';
        outEl.appendChild(el);
      });

      lastReadingText = lines.join('\n');
      if (copyBtn) copyBtn.disabled = false;
    }

    drawBtn.addEventListener('click', drawSpread);

    if (copyBtn) {
      copyBtn.addEventListener('click', function () {
        if (!lastReadingText) return;
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(lastReadingText).then(function () {
            if (window.BibisgoToast) window.BibisgoToast('Tarot reading copied to clipboard');
          });
        } else {
          window.prompt('Copy reading:', lastReadingText);
        }
      });
    }

    // Reference table rendering & filtering
    function renderRefTable() {
      if (!refBody) return;
      const q = (refSearch ? refSearch.value : '').trim().toLowerCase();
      const s = refSuit ? refSuit.value : 'all';
      const rows = TAROT_DECK.filter(function (c) {
        if (s !== 'all' && c.suit !== s) return false;
        if (!q) return true;
        return (c.name + ' ' + c.suit + ' ' + c.upright + ' ' + c.reversed + ' ' + c.prompt).toLowerCase().indexOf(q) >= 0;
      });
      refBody.innerHTML = rows.map(function (c) {
        return '<tr>' +
          '<td><strong>' + suitIcon(c.suit) + ' ' + escapeHTML(c.name) + '</strong><br><span style="font-size:0.78rem;color:var(--text-muted);">' + escapeHTML(c.suit) + '</span></td>' +
          '<td>' + escapeHTML(c.upright) + '</td>' +
          '<td>' + escapeHTML(c.reversed) + '</td>' +
          '<td><em>' + escapeHTML(c.prompt) + '</em></td>' +
        '</tr>';
      }).join('');
    }

    if (refSearch) refSearch.addEventListener('input', renderRefTable);
    if (refSuit) refSuit.addEventListener('change', renderRefTable);
    renderRefTable();
    drawSpread();
  }

  function escapeHTML(str) {
    return String(str || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function initAll() {
    initTipsTabs();
    initBeatCalculator();
    initStcPerspectiveBuilder();
    initTarotOracle();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initAll);
  } else {
    initAll();
  }
})();
