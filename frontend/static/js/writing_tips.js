// Bibis-go Writing Tips: Tabs, Save the Cat! Beat Word-Count Calculator, and 78-Card Tarot Story Oracle
(function () {
  'use strict';

  // --- 1. Tab Switching (with URL hash persistence) ---
  function initTipsTabs() {
    const tabBar = document.querySelector('[data-tips-tabs]');
    if (!tabBar) return;
    const buttons = Array.from(tabBar.querySelectorAll('[data-tips-tab]'));
    const panels = Array.from(document.querySelectorAll('[data-tips-panel]'));

    function activate(tabId, updateHash) {
      let matched = false;
      buttons.forEach(function (btn) {
        const on = btn.dataset.tipsTab === tabId;
        btn.classList.toggle('active', on);
        btn.setAttribute('aria-selected', on ? 'true' : 'false');
        if (on) matched = true;
      });
      if (!matched && buttons.length) {
        tabId = buttons[0].dataset.tipsTab;
        buttons[0].classList.add('active');
        buttons[0].setAttribute('aria-selected', 'true');
      }
      panels.forEach(function (p) {
        const show = p.dataset.tipsPanel === tabId;
        p.classList.toggle('hidden', !show);
        p.hidden = !show;
      });
      if (updateHash && window.history && window.history.replaceState) {
        window.history.replaceState(null, '', '#' + tabId);
      }
    }

    buttons.forEach(function (btn) {
      btn.addEventListener('click', function () {
        activate(btn.dataset.tipsTab, true);
      });
    });

    window.addEventListener('hashchange', function () {
      const h = (window.location.hash || '').replace(/^#/, '');
      if (h) activate(h, false);
    });

    const initialHash = (window.location.hash || '').replace(/^#/, '');
    activate(initialHash || 'psychology', false);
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
      heroView: 'Sees themselves as trapped in a closed space with an unnatural or ruthless predator—survival requires exposing the primal sin that invited the threat inside.',
      villainView: 'Sees themselves as defending their territory, enforcing natural order, or collecting a debt that someone’s hubris rightfully invited.',
      blindSpot: 'Assumes the threat is purely monstrous, missing the human vulnerability or systemic sin keeping the doors locked.'
    },
    fleece: {
      name: 'Golden Fleece',
      heroView: 'Sees themselves on an epic road with a loyal crew pursuing a decisive prize or objective that will finally validate them.',
      villainView: 'Sees themselves on a righteous crusade to claim or guard the exact same prize—and views the protagonist as a thief or reckless saboteur.',
      blindSpot: 'Obsesses over the external trophy while ignoring how the journey is quietly reshaping their own soul and alliances.'
    },
    bottle: {
      name: 'Out of the Bottle',
      heroView: 'Feels handed a miraculous windfall, curse, or strange rule—trying to master or survive its unintended fallout before time runs out.',
      villainView: 'Believes they alone deserve to wield the miracle/power—or treats the protagonist’s gift as an illegitimate shortcut that must be seized or punished.',
      blindSpot: 'Hopes magic, luck, or a clever loophole will fix an internal problem that actually demands honest growth.'
    },
    dude: {
      name: 'Dude with a Problem',
      heroView: 'Sees themselves as an ordinary person blindsided by an unfair catastrophe, forced to improvise just to protect loved ones and stay alive.',
      villainView: 'Sees themselves as executing a meticulously engineered master plan—and views the protagonist as an infuriatingly lucky amateur who refuses to stay down.',
      blindSpot: 'Underestimates how much agency and cunning they will need to claim once pure survival is no longer enough.'
    },
    rites: {
      name: 'Rites of Passage',
      heroView: 'Feels caught in an unavoidable life transition (grief, coming of age, exile, identity) and tries the wrong coping mechanism before finding acceptance.',
      villainView: 'Refuses to accept change or loss—weaponising nostalgia, bitterness, or control to freeze the world in place.',
      blindSpot: 'Treats an external rival as the whole source of their pain when half the battle is their own refusal to grieve or grow.'
    },
    buddy: {
      name: 'Buddy Love',
      heroView: 'Feels incomplete alone and is drawn toward (or forced beside) a counterpart who carries the exact missing truth they need.',
      villainView: 'Views their obsession, rivalry, or possessive attachment as a grand romance, loyalty pact, or “only I truly understand you” bond.',
      blindSpot: 'Clings to pride or old wounds that keep pushing away the one ally—or blinds them to a toxic mirror relationship.'
    },
    whydunit: {
      name: 'Whydunit',
      heroView: 'Sees themselves as an investigator peeling back polite lies to uncover a dark secret buried beneath society’s facade.',
      villainView: 'Sees themselves as a brilliant chessmaster protecting a necessary secret or fragile order—convinced the truth would do more harm than the cover-up.',
      blindSpot: 'Assumes uncovering the facts will stay clean and clinical, until the dark truth implicates someone they love—or themselves.'
    },
    fool: {
      name: 'Fool Triumphant',
      heroView: 'Sees themselves as the underestimated outsider whose unconventional honesty or wit quietly exposes a pompous establishment.',
      villainView: 'Sees themselves as a once-mocked underdog who finally clawed their way to power and will crush anyone who dares look down on them again (think Haman or Iago).',
      blindSpot: 'Dismisses the opponent’s competence too early—or risks becoming the very snob they set out to topple.'
    },
    institutionalized: {
      name: 'Institutionalized',
      heroView: 'Caught inside a powerful family, guild, empire, or creed—forced to choose whether to join, reform, burn it down, or break free.',
      villainView: 'Sees themselves as the devoted guardian of the institution’s sacred survival (“the guild/empire must endure, whatever the personal cost”).',
      blindSpot: 'Struggles to separate personal identity from the group’s approval or inherited dogma.'
    },
    superhero: {
      name: 'Superhero',
      heroView: 'Carries an extraordinary gift or burden, misunderstood by ordinary peers while facing a nemesis built to match their exact strengths.',
      villainView: 'Genuinely believes they are the misunderstood visionary or chosen saviour willing to make “hard choices” that weaker people cannot stomach.',
      blindSpot: 'Believes only they can carry the burden alone—breeding isolation, hubris, and tragic overreach.'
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
        ? 'Mirror-Genre Clash: Both characters believe they are the rightful protagonist of the exact same "' + h.name + '" story—making the antagonist a dark mirror showing what the hero could become.'
        : 'Cross-Genre Collision: Your protagonist acts as if survival/success obeys "' + h.name + '" rules, while your antagonist operates by "' + v.name + '" logic—so every scene creates organic misunderstanding and moral friction without either side acting stupid.';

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
