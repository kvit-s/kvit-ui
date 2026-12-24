// kvit-ui's script for an app's phone pages (phone/static/base.js), which
// every page has before the app's own (/app.js). Every page works without
// it; it adds what a page alone cannot do: going where a pressed
// notification says, keeping what is typed until it is sent, showing a
// press at once, sending forms so that one not sent stays in its page,
// making the phone's pictures into PNGs before they are sent, letting long
// addresses and paths break in a table, scrolling to a question or the message
// box, live updates, the tabs' counts, asking again while a list is shown, and
// Allow notifications.
//
// The app's script reaches what it shares through window.kvitPhone:
//   kvitPhone.typing()           whether the owner is typing in the page
//   kvitPhone.whileTyping(check) adds a check typing() asks, such as quotes
//                                gathered and not yet sent
//   kvitPhone.showChanged(words) shows the line at the foot that says the
//                                page changed ("Changed · Reload"), with
//                                other words before Reload when given
//   kvitPhone.wire(form)         wires a form the app drew into the page
//   kvitPhone.drawAgain(id, html) puts a part in place, as live updates do
//   kvitPhone.goTo(address)      goes to a page of the pages
//   kvitPhone.query              the query of the address the page was opened
//                                at, whose words about a form are taken out
//                                of the address once they have been read
//   kvitPhone.keep(form, name, value) keeps something more of the app's with
//                                a form's draft, such as passages quoted, for
//                                the question the form asks; null forgets it
//   kvitPhone.kept(form, name)   what was kept so, null for nothing
//   kvitPhone.ageWords(ms)       the words of an age, which the app's script
//                                may put a function of its own in place of
// and a part drawn again sends the event 'kvit:drawn' from its element, for
// an app that finishes drawing it (maths, diagrams), and a form that was not
// sent the event 'kvit:unsent', for an app that changed something as it was
// pressed.
'use strict';

(function () {
  const body = document.body;
  const api = {};
  window.kvitPhone = api;

  // ---- what the last form did comes in the page's address (Back in
  // phone/pages.go), and is taken out of it once it has been read: the page is
  // asked for again at its address, by Reload, by a live update or by the
  // phone, and would say it again, forget the next message's draft for the
  // one that was sent, and open at the top for its notice.
  api.query = new URLSearchParams(location.search);
  const answered = api.query.has('said') || api.query.has('refused');
  if (answered) {
    const aboutTheForm = new Set(['said', 'words', 'refused', 'draft']);
    const rest = location.search.slice(1).split('&').filter((part) => !aboutTheForm.has(part.split('=')[0])).join('&');
    history.replaceState(history.state, '', location.pathname + (rest ? '?' + rest : '') + location.hash);
  }
  // opened is whether the page was opened, rather than asked for again.
  const navigation = performance.getEntriesByType ? performance.getEntriesByType('navigation')[0] : null;
  const opened = !navigation || navigation.type === 'navigate';

  // ---- the page a pressed notification names. The service worker (sw.js)
  // keeps it, then tells the pages already open; a page that opens after the
  // press finds it kept. Either way the page goes there itself, since an
  // iPhone does not reliably send its own window there.
  const openedKey = '/opened-from-notification';
  let goingTo = '';
  // goTo goes to address, and answers whether it left this page for it.
  function goTo(address) {
    const to = new URL(address, location.href);
    if (to.origin !== location.origin) return false;
    if (to.href === goingTo) return true;
    if (to.pathname + to.search === location.pathname + location.search) return false;
    goingTo = to.href;
    body.classList.add('leaving');
    location.assign(to.href);
    return true;
  }
  api.goTo = goTo;
  async function forgetPressed() {
    if (window.caches) await (await caches.open('kvit-notification')).delete(openedKey);
  }
  // openPressed goes where a pressed notification said, and answers whether
  // it went. It goes before it forgets, so that a page left meanwhile still
  // has it to find, where it is already.
  async function openPressed() {
    if (!window.caches) return false;
    try {
      const cache = await caches.open('kvit-notification');
      const kept = await cache.match(openedKey);
      if (!kept) return false;
      const pressed = await kept.json();
      const went = Boolean(pressed && pressed.url && Date.now() - pressed.at < 60000 && goTo(pressed.url));
      await cache.delete(openedKey);
      return went;
    } catch (e) {
      // Nothing kept, or nothing to keep it in.
      return false;
    }
  }
  openPressed();
  if ('serviceWorker' in navigator) {
    navigator.serviceWorker.addEventListener('message', (event) => {
      if (!event.data || !event.data.open) return;
      goTo(event.data.open);
      forgetPressed().catch(() => {});
    });
    if (navigator.serviceWorker.startMessages) navigator.serviceWorker.startMessages();
  }

  // ---- the service worker, which shows notifications
  let registration = null;
  if ('serviceWorker' in navigator) {
    navigator.serviceWorker.register('/sw.js').then((r) => {
      registration = r;
      return navigator.serviceWorker.ready;
    }).then((r) => {
      registration = r;
      closeSeenNotifications();
      closeSettled();
      setUpNotifications();
    }).catch(() => {});
  }

  // ---- drafts: what is typed in a form (data-draft) is kept, field by field
  // (data-draft-field), with the options picked in it and what the app keeps
  // with it (keep), until the page that answers it names the draft to forget
  // (data-clear-draft).
  const draftStart = (form) => 'draft:' + form.dataset.draft + ':';
  const draftKey = (form, field) => draftStart(form) + field.dataset.draftField;
  const draftFields = (form) => form.querySelectorAll('[data-draft-field]');
  const questionOf = (form) => form.dataset.question || '';

  // held is what is kept of the draft whose keys start with start, by key.
  function held(start) {
    const found = {};
    for (let i = 0; i < localStorage.length; i++) {
      const key = localStorage.key(i);
      if (key.startsWith(start)) found[key] = localStorage.getItem(key);
    }
    return found;
  }
  const same = (a, b) => Object.keys(a).length === Object.keys(b).length && Object.keys(a).every((key) => a[key] === b[key]);

  function putAway(key, value) {
    if (value) localStorage.setItem(key, value);
    else localStorage.removeItem(key);
  }
  const keepWords = (form, field) => putAway(draftKey(form, field), field.value);

  // What is kept beside the words is kept for the question the form asks, so
  // that it is not put into the next one.
  function keepBeside(form, name, value) {
    const nothing = value === null || value === undefined;
    putAway(draftStart(form) + name, nothing ? '' : JSON.stringify({question: questionOf(form), value}));
  }
  function keptBeside(form, name) {
    try {
      const found = JSON.parse(localStorage.getItem(draftStart(form) + name));
      return found && found.question === questionOf(form) ? found.value : null;
    } catch (e) {
      return null;
    }
  }
  api.keep = (form, name, value) => {
    if (!form.dataset.draft) return;
    const before = localStorage.getItem(draftStart(form) + 'app-' + name);
    keepBeside(form, 'app-' + name, value);
    if (localStorage.getItem(draftStart(form) + 'app-' + name) !== before) edited(form);
  };
  api.kept = (form, name) => (form.dataset.draft ? keptBeside(form, 'app-' + name) : null);

  // The options of a form: which are picked otherwise than the page drew
  // them, and which are picked, by the field's name.
  const choicesOf = (form) => [...form.elements].filter((each) =>
    each.name && each.matches('input[type="radio"], input[type="checkbox"], select'));
  function repicked(choice) {
    if (!choice.matches('select')) return choice.checked !== choice.defaultChecked;
    const options = [...choice.options];
    if (choice.multiple || options.some((option) => option.defaultSelected)) {
      return options.some((option) => option.selected !== option.defaultSelected);
    }
    return choice.selectedIndex > 0;
  }
  const valuesOf = (choice) => (choice.matches('select') ? [...choice.options] : [choice]);
  const isPicked = (value) => (value.matches('option') ? value.selected : value.checked);
  function keepPicks(form) {
    const choices = choicesOf(form);
    let picks = null;
    if (choices.some(repicked)) {
      picks = {};
      for (const choice of choices) {
        const picked = valuesOf(choice).filter(isPicked).map((each) => each.value);
        picks[choice.name] = [...(picks[choice.name] || []), ...picked];
      }
    }
    keepBeside(form, 'picked', picks);
  }
  // An option the question no longer has leaves the field as the page drew it.
  function pickAgain(form) {
    const picks = keptBeside(form, 'picked');
    if (!picks) return;
    for (const [name, picked] of Object.entries(picks)) {
      const values = choicesOf(form).filter((choice) => choice.name === name).flatMap(valuesOf);
      if (!picked.every((value) => values.some((each) => each.value === value))) continue;
      for (const each of values) {
        if (each.matches('option')) each.selected = picked.includes(each.value);
        else each.checked = picked.includes(each.value);
      }
    }
  }

  // ---- a form sent and not answered, as when the connection drops, may have
  // been taken. Its id (the field data-form-id, from FormID) is kept with what
  // was sent, and put back in the form when the page is drawn again with the
  // same in it, so that sent again it is taken once. What was sent also says
  // what of the draft an answer is about, since more may have been typed.
  const sentKey = (draft) => 'sent:' + draft;
  const lastSentKey = 'sent-last';
  const idOf = (form) => form.querySelector('[data-form-id]');
  // sentIDs are the ids forms on this page have been sent with.
  const sentIDs = new WeakMap();
  function sentOf(draft) {
    try {
      return JSON.parse(localStorage.getItem(sentKey(draft)));
    } catch (e) {
      return null;
    }
  }
  function noteSent(form) {
    const id = idOf(form);
    if (id) sentIDs.set(form, id.value);
    try {
      const draft = form.dataset.draft || '';
      sessionStorage.setItem(lastSentKey, draft);
      if (!draft) return;
      for (const field of draftFields(form)) keepWords(form, field);
      keepPicks(form);
      localStorage.setItem(sentKey(draft), JSON.stringify({id: id ? id.value : '', question: questionOf(form),
        action: form.getAttribute('action'), held: held(draftStart(form))}));
    } catch (e) {
      // Sent all the same, where the phone keeps nothing.
    }
  }
  // edited gives a form that was sent and has changed since an id of its own,
  // made as FormID makes one: it is another message.
  function edited(form) {
    const id = idOf(form);
    if (!id || form.dataset.sending || sentIDs.get(form) !== id.value) return;
    sentIDs.delete(form);
    id.value = [...crypto.getRandomValues(new Uint8Array(16))].map((b) => b.toString(16).padStart(2, '0')).join('');
    if (form.dataset.draft) localStorage.removeItem(sentKey(form.dataset.draft));
  }
  function sendAsBefore(form) {
    const sent = sentOf(form.dataset.draft);
    const id = idOf(form);
    if (!sent || !sent.id || !id || Object.keys(sent.held).length === 0) return;
    if (sent.question !== questionOf(form) || sent.action !== form.getAttribute('action')) return;
    // What the page shows is what was sent, and not only what is kept.
    if (!same(sent.held, held(draftStart(form)))) return;
    if ([...draftFields(form)].some((field) => field.value !== (sent.held[draftKey(form, field)] || ''))) return;
    id.value = sent.id;
    sentIDs.set(form, sent.id);
  }

  // The draft a page names is forgotten once, as the page is opened, and no
  // more of it than was sent.
  const cleared = body.dataset.clearDraft;
  if (cleared) {
    const sent = sentOf(cleared);
    for (const [key, value] of Object.entries(held('draft:' + cleared + ':'))) {
      if (sent ? sent.held[key] === value : opened) localStorage.removeItem(key);
    }
    localStorage.removeItem(sentKey(cleared));
  }
  if (answered) {
    const last = sessionStorage.getItem(lastSentKey);
    if (last) localStorage.removeItem(sentKey(last));
    sessionStorage.removeItem(lastSentKey);
  }

  // keepDraft fills a form with its draft, and keeps what changes in it.
  const drafted = new WeakSet();
  function keepDraft(form) {
    if (drafted.has(form)) return;
    drafted.add(form);
    if (form.dataset.draft) {
      for (const field of draftFields(form)) {
        const kept = localStorage.getItem(draftKey(form, field));
        if (kept && !field.value) field.value = kept;
        field.addEventListener('input', () => keepWords(form, field));
      }
      pickAgain(form);
      form.addEventListener('change', () => keepPicks(form));
      sendAsBefore(form);
    }
    form.addEventListener('input', () => edited(form));
    form.addEventListener('change', () => edited(form));
  }

  // ---- sending: the press says what is happening, and pictures go as PNGs
  const pictureSide = 2560;

  function loadImage(file) {
    return new Promise((resolve, reject) => {
      const image = new Image();
      image.onload = () => resolve(image);
      image.onerror = reject;
      image.src = URL.createObjectURL(file);
    });
  }

  async function asPNG(file) {
    const image = await loadImage(file);
    const scale = Math.min(1, pictureSide / Math.max(image.naturalWidth, image.naturalHeight));
    const canvas = document.createElement('canvas');
    canvas.width = Math.max(1, Math.round(image.naturalWidth * scale));
    canvas.height = Math.max(1, Math.round(image.naturalHeight * scale));
    canvas.getContext('2d').drawImage(image, 0, 0, canvas.width, canvas.height);
    URL.revokeObjectURL(image.src);
    return new Promise((resolve) => canvas.toBlob(resolve, 'image/png'));
  }

  // ---- pictures chosen for a form. A phone's chooser gives the field only
  // what was chosen last, in place of what it held, so each choice is added
  // to a list kept here, shown under the field with a Remove beside each, and
  // the list is what is sent.
  const chosen = new WeakMap();

  function drawChosen(form, list) {
    const pictures = chosen.get(form);
    list.replaceChildren();
    pictures.forEach((picture, i) => {
      const row = document.createElement('div');
      row.className = 'chosen-picture';
      const small = document.createElement('img');
      small.alt = 'Picture ' + (i + 1);
      small.src = picture.address;
      const remove = document.createElement('button');
      remove.type = 'button';
      remove.className = 'quiet';
      remove.textContent = 'Remove';
      remove.setAttribute('aria-label', 'Remove picture ' + (i + 1));
      remove.addEventListener('click', () => {
        URL.revokeObjectURL(picture.address);
        pictures.splice(i, 1);
        drawChosen(form, list);
        edited(form);
      });
      row.append(small, remove);
      list.append(row);
    });
  }

  function keepChosen(form) {
    const field = form.querySelector('input[type="file"]');
    if (!field || chosen.has(form)) return;
    chosen.set(form, []);
    const label = field.closest('label');
    const list = document.createElement('div');
    list.className = 'chosen-pictures';
    (label || field).after(list);
    if (label) label.classList.add('adds');
    field.addEventListener('change', () => {
      for (const file of field.files) chosen.get(form).push({file, address: URL.createObjectURL(file)});
      // Emptied, the field takes the same picture again after a Remove.
      field.value = '';
      drawChosen(form, list);
    });
  }

  // The press says what is happening (data-busy), and the form's presses
  // wait, until what busy answers is called. A disabled button is not sent
  // with its form, so one that means something leaves its name and value
  // behind in a field. A press may stand outside its form, naming it
  // (form="…").
  function busy(form, pressed) {
    const buttons = [...form.elements].filter((each) => each.matches('button[type="submit"]') && !each.disabled);
    const button = pressed || buttons[0];
    if (!button) return () => {};
    const words = [...button.childNodes];
    if (button.dataset.busy) button.textContent = button.dataset.busy;
    const kept = document.createElement('input');
    if (button.name) {
      kept.type = 'hidden';
      kept.name = button.name;
      kept.value = button.value;
      form.append(kept);
    }
    for (const each of buttons) each.disabled = true;
    return () => {
      button.replaceChildren(...words);
      kept.remove();
      for (const each of buttons) each.disabled = false;
    };
  }

  // bodyOf is what a form sends, with its pictures as PNGs, written as the
  // browser writes it: an app may read it in the form's own way alone.
  async function bodyOf(form, kind, pictures) {
    const data = new FormData(form);
    if (pictures.length > 0) {
      const {name} = form.querySelector('input[type="file"]');
      data.delete(name);
      let n = 0;
      for (const file of pictures) {
        n++;
        const png = await asPNG(file);
        if (png) data.append(name, png, 'picture-' + n + '.png');
      }
      return data;
    }
    if (kind === 'multipart/form-data') return data;
    return new URLSearchParams([...data].map(([name, value]) =>
      [name, (typeof value === 'string' ? value : value.name).replace(/\r\n?|\n/g, '\r\n')]));
  }

  // The reason a page gives for not doing what a form asked, "" for none.
  function reasonIn(page) {
    const words = page.querySelector('.notice.refused, main .empty');
    return words ? words.textContent.trim() : '';
  }

  // show puts a page the app answered a form with in place of this one, as
  // the browser does. The address stays this page's, so that Reload asks for
  // it and does not send the form again.
  function show(html) {
    unfollow();
    document.open();
    document.write(html);
    document.close();
  }

  // goOnTo loads the page a form is answered with. An address that is this
  // page's but for its place in it (#…) would only be scrolled to.
  function goOnTo(to) {
    if (to.hash && to.href.split('#')[0] === location.href.split('#')[0]) {
      history.replaceState(history.state, '', to.href);
      location.reload();
    } else {
      location.assign(to.href);
    }
  }

  // sending is whether a form is on its way, or the page that answers it.
  let sending = false;

  // wire readies a form: its draft, and for one that posts its pictures, its
  // press, and sending it once. A form drawn again by live updates is wired
  // as it arrives.
  function wire(form) {
    keepDraft(form);
    // A search only asks for another page.
    if (form.method !== 'post' || form.dataset.wired) return;
    form.dataset.wired = '1';
    keepChosen(form);
    // The script sends the form, since the browser would put its own error,
    // or Tailscale's, in place of a page whose form does not arrive.
    form.addEventListener('submit', async (event) => {
      if (form.dataset.sending) {
        event.preventDefault();
        return;
      }
      if (event.defaultPrevented) return;
      const pressed = event.submitter;
      // The press may say otherwise than its form where and how it is sent.
      const said = (what) => (pressed && pressed.getAttribute('form' + what)) || form.getAttribute(what) || '';
      if (said('method').toLowerCase() !== 'post') return;
      const pictures = (chosen.get(form) || []).map((picture) => picture.file);
      noteSent(form);
      form.dataset.sending = '1';
      const ready = busy(form, pressed);
      hideLine('unsent');
      // A page shown elsewhere is the browser's to ask for.
      if (said('target') && pictures.length === 0) return;
      event.preventDefault();
      sending = true;
      const stay = () => {
        sending = false;
        delete form.dataset.sending;
        ready();
        body.classList.remove('leaving');
      };
      // Not sent, the page stays as it is, with its words and its pictures.
      const notSent = (reason) => {
        stay();
        const sent = form.dataset.draft && sentOf(form.dataset.draft);
        if (sent && !same(sent.held, held(draftStart(form)))) edited(form);
        showLine('unsent', 'Not sent · ' + (reason || 'check the connection'));
        form.dispatchEvent(new CustomEvent('kvit:unsent', {bubbles: true}));
      };
      try {
        // The header has Back (phone/pages.go) name the page to go on to,
        // which would otherwise be asked for here and again as it is loaded.
        const answer = await fetch(new URL(said('action'), location.href), {method: 'POST', credentials: 'same-origin',
          headers: {'Kvit-Form': '1'}, body: await bodyOf(form, said('enctype').toLowerCase(), pictures)});
        const address = answer.redirected ? answer.url : answer.headers.get('Location');
        if (address) {
          const to = new URL(address, answer.url);
          const refused = to.searchParams.get('refused');
          if (refused && pictures.length > 0 && to.pathname === location.pathname) {
            notSent(refused);
            edited(form);
            return;
          }
          goOnTo(to);
          return;
        }
        // Tailscale answers while the app is not running (phone/gate.go).
        if (!answer.headers.has('Kvit-Phone')) {
          notSent('');
          return;
        }
        const words = await answer.text();
        if (!(answer.headers.get('Content-Type') || '').startsWith('text/html')) {
          if (answer.ok && pictures.length === 0) stay();
          else notSent(answer.ok ? '' : words.trim().slice(0, 200));
          return;
        }
        // A form with pictures is answered with a page to go on to (Back), and
        // stays after any other answer, as does one the app says why it did
        // not take. The page is shown where it is the answer: what the form
        // did, or the form again with what was wrong in it.
        const page = new DOMParser().parseFromString(words, 'text/html');
        const reason = reasonIn(page);
        if (pictures.length > 0 || (!answer.ok && reason && !page.querySelector('main form'))) notSent(reason);
        else show(words);
      } catch (e) {
        notSent('');
      }
    });
  }
  api.wire = wire;
  for (const form of document.querySelectorAll('form')) wire(form);

  // ---- a press shows at once: the next page takes a moment to come, and a
  // page shown full screen from the home screen has no bar of its own that
  // says it is coming. Safari draws :active only once a touch is listened to.
  document.addEventListener('touchstart', () => {}, {passive: true});
  document.addEventListener('click', (event) => {
    if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    const link = event.target.closest('a[href]');
    if (!link || link.target || link.hasAttribute('download')) return;
    const to = new URL(link.href, location.href);
    if (to.origin !== location.origin || (to.pathname === location.pathname && to.search === location.search && to.hash)) return;
    body.classList.add('leaving');
  });
  document.addEventListener('submit', (event) => {
    if (!event.defaultPrevented || event.target.dataset.sending) body.classList.add('leaving');
  });
  // A page shown again from the phone's history is not leaving. It is the page
  // as it was drawn then, before what happened since, so a page drawn for a
  // link (data-again) is asked for again, and one with something typed in it
  // says it changed instead, as a live update does. The answer to a form is
  // left as it is: asking for it again would send the form again.
  window.addEventListener('pageshow', (event) => {
    body.classList.remove('leaving');
    if (event.persisted) sending = false;
    if (!event.persisted || !body.dataset.again) return;
    if (typing()) showChanged();
    else askAgain(showChanged);
  });

  // ---- a long address or path in a table may break after each run of slashes
  // in it (a Windows path's lean the other way), and a name between them that
  // is still long, of 24 characters or more, after its hyphens, underscores and
  // dots. It does not break at the dots of a version's number (0.12.3), nor at
  // the dot before a file's ending, which would stand alone on a line, unless
  // it has nowhere else to. Inside a word it breaks only where the word itself
  // is that long, such as a commit's number: after every twelve characters,
  // never fewer than twelve from its end. A table's column is as wide as its
  // longest word (base.css), and would be as wide as all of it. The places are
  // <wbr>, which add nothing to what is copied or quoted. What is one such word
  // is .long-word, which keeps it whole when it fits its column. Outside links
  // and code only a word with a slash in it is one, so that no other word
  // breaks; and a formula (\(…\), \[…\], $$…$$), which the app may draw later,
  // is left as it is, with the words around it.
  const longWords = /([!-~]{17,})/;
  const longNames = /[^/\\]{24,}/g;
  const inName = /(?!\d\.\d)[^_.-](?:[_-]+(?=[^\W_])|\.+(?=[^\W_]+[_.-]+[^\W_]))|[^_.-]{12}(?=[^_.-]{12})/g;
  const atAnyDot = /[^_.-]\.+(?=[^\W_])/g;
  function withBreaks(word) {
    const pieces = word.replace(longNames, (name) => {
      const broken = name.replace(inName, '$&\0');
      return broken === name ? name.replace(atAnyDot, '$&\0') : broken;
    }).replace(/[^/\\][/\\]+(?=.)/g, '$&\0').split('\0');
    return pieces.flatMap((piece, i) => (i ? [document.createElement('wbr'), piece] : [piece]));
  }
  function breakPaths(part) {
    for (const cell of part.querySelectorAll('.md :is(td, th)')) {
      const texts = document.createTreeWalker(cell, NodeFilter.SHOW_TEXT);
      const all = [];
      while (texts.nextNode()) if (longWords.test(texts.currentNode.data)) all.push(texts.currentNode);
      for (const text of all) {
        const inside = text.parentElement.closest('a, code');
        if (text.parentElement.closest('svg, math')) continue;
        if (!text.parentElement.closest('code') && /\\[([]|\$\$/.test((inside || cell).textContent)) continue;
        // Split by its long words, every second part is one.
        const parts = text.data.split(longWords).flatMap((words, i) => {
          if (i % 2 === 0 || (!inside && !/[/\\]/.test(words))) return [words];
          const word = withBreaks(words);
          if (inside || word.length < 2) return word;
          const whole = document.createElement('span');
          whole.className = 'long-word';
          whole.append(...word);
          return [whole];
        });
        if (parts.some((each) => typeof each !== 'string')) text.replaceWith(...parts.filter((each) => each !== ''));
      }
      for (const each of cell.querySelectorAll('a, code')) {
        if (each.querySelector('wbr') && !/\s/.test(each.textContent)) each.classList.add('long-word');
      }
    }
  }
  breakPaths(document);

  // ---- the question a page asks (form[data-question]), or its message box
  // (form[data-message]), stands under what it answers, which can be long.
  // The page opens scrolled to it, with its foot at the foot of the screen so
  // that the end of what is above shows, and while it is off the screen a
  // press ([data-go-to]) goes back to it.
  const question = document.querySelector('form[data-question]');
  const messageBox = document.querySelector('form[data-message]');
  const answerPlace = question || messageBox;
  const answerPress = document.querySelector('[data-go-to]');
  // shown is the part of the screen the page's bars leave the page.
  const topBar = document.querySelector('.bar');
  const tabs = document.querySelector('.tabs');
  const shown = () => ({
    top: topBar ? topBar.getBoundingClientRect().bottom : 0,
    bottom: tabs ? tabs.getBoundingClientRect().top : window.innerHeight,
  });
  if (answerPlace) {
    const gap = 12;
    // How much of the question or box shows before the press to it is put away.
    const enough = 40;
    // placeOfAnswer is where the page scrolls to show the question or box: its
    // foot a gap above the foot of the screen, or, taller than the screen, its
    // head a gap under the bar.
    const placeOfAnswer = () => {
      const {top, bottom} = shown();
      const r = answerPlace.getBoundingClientRect();
      const by = r.height <= bottom - top - 2 * gap ? r.bottom - (bottom - gap) : r.top - (top + gap);
      return Math.max(0, Math.round(window.scrollY + by));
    };
    const goToAnswer = (smooth) => {
      const reduced = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      window.scrollTo({top: placeOfAnswer(), behavior: smooth && !reduced ? 'smooth' : 'auto'});
    };

    // The page goes there when it is opened, and when it is drawn again for a
    // question it did not show before, or for a message box it did not show
    // before (each named by its data- value); drawn again for the same, as a
    // live update does, it stays where it was read. A page that says what a
    // press did, or why not, stays at the top, where it says it.
    const seenKey = 'answer-place:' + location.pathname;
    const seen = question ? 'question ' + question.dataset.question : 'message ' + messageBox.dataset.message;
    const shownBefore = sessionStorage.getItem(seenKey) === seen;
    sessionStorage.setItem(seenKey, seen);
    if ((opened || !shownBefore) && !document.querySelector('body > .notice')) {
      goToAnswer(false);
      // Pictures, maths and diagrams above it take their height after the
      // page is drawn, which pushes it down, what is above may grow, and a
      // page drawn again is scrolled by the browser back to where it was read:
      // until the owner touches the page, it is kept in its place for a few
      // seconds.
      let held = true;
      const letGo = () => {
        held = false;
      };
      for (const what of ['touchstart', 'pointerdown', 'wheel', 'keydown']) {
        window.addEventListener(what, letGo, {passive: true, once: true});
      }
      setTimeout(letGo, 10000);
      const keep = () => {
        if (held) goToAnswer(false);
      };
      window.addEventListener('load', keep);
      window.addEventListener('scroll', keep, {passive: true});
      if (window.ResizeObserver) {
        new ResizeObserver(keep).observe(document.querySelector('main') || body);
      }
    }

    // The press shows while less than a little of the question or box is on
    // the screen, its arrow pointing the way to it.
    if (answerPress) {
      let asked = false;
      const placePress = () => {
        asked = false;
        const {top, bottom} = shown();
        const r = answerPlace.getBoundingClientRect();
        const below = r.top > bottom - enough;
        const above = r.bottom < top + enough;
        answerPress.hidden = !below && !above;
        answerPress.classList.toggle('above', above);
      };
      const askPlace = () => {
        if (asked) return;
        asked = true;
        requestAnimationFrame(placePress);
      };
      window.addEventListener('scroll', askPlace, {passive: true});
      window.addEventListener('resize', askPlace);
      if (window.ResizeObserver) new ResizeObserver(askPlace).observe(document.querySelector('main') || body);
      answerPress.addEventListener('click', () => goToAnswer(true));
      placePress();
    }
  }

  // ---- whether the owner is typing: words in a field, an option picked that
  // the page did not draw as picked, a picture chosen, a form being sent, or
  // what the app says
  const typingChecks = [];
  api.whileTyping = (check) => typingChecks.push(check);

  function typing() {
    if (sending) return true;
    const active = document.activeElement;
    if (active && (active.tagName === 'TEXTAREA' || active.tagName === 'INPUT')) return true;
    for (const field of document.querySelectorAll('textarea')) if (field.value) return true;
    for (const form of document.querySelectorAll('form[data-wired]')) {
      if ((chosen.get(form) || []).length > 0 || choicesOf(form).some(repicked)) return true;
    }
    return typingChecks.some((check) => check());
  }
  api.typing = typing;

  // ---- the line at the foot (.changed): the page changed, a form was not
  // sent, or the PC does not answer. Reload stands in it once the page has
  // changed, since it throws away what is on the page.
  const changedBar = document.querySelector('.changed');
  let line = '';
  let changed = '';

  function showLine(what, words) {
    if (!changedBar) return;
    const reload = changedBar.querySelector('a');
    if (reload) reload.hidden = !changed;
    if (what === 'changed') words = changed;
    else if (changed) words += ' · ';
    changedBar.firstChild.textContent = words;
    changedBar.hidden = false;
    line = what;
  }
  // hideLine takes a line down once it no longer holds.
  function hideLine(what) {
    if (!changedBar || line !== what) return;
    line = '';
    if (changed) showLine('changed');
    else changedBar.hidden = true;
  }
  function showChanged(words) {
    if (!changedBar) return;
    if (words) changed = words + ' ';
    else if (!changed) changed = changedWords;
    showLine('changed');
  }
  const changedWords = changedBar ? changedBar.firstChild.textContent : '';
  api.showChanged = showChanged;

  // ---- the page asked for again by itself. It is asked for first, and
  // loaded once it is there, since the browser would put its own error in
  // place of a page that can be read. While the PC does not answer, the page
  // says so and asks again every few seconds. What was begun in the page
  // meanwhile keeps it, and whenKept is told.
  let asking = false;
  let retry = 0;
  async function askAgain(whenKept) {
    if (asking) return;
    asking = true;
    clearTimeout(retry);
    const given = new AbortController();
    const upTo = setTimeout(() => given.abort(), 15000);
    let there = false;
    try {
      const answer = await fetch(location.href, {credentials: 'same-origin', cache: 'no-store', signal: given.signal});
      // The app's own refusal, as of a page that is gone, is shown (the header
      // is phone/gate.go's); Tailscale's, while the app is not running, is not.
      there = answer.ok || (answer.status < 500 && answer.headers.has('Kvit-Phone'));
    } catch (e) {
      // Not connected.
    }
    clearTimeout(upTo);
    asking = false;
    // Shown again, the page asks again.
    if (document.visibilityState !== 'visible') return;
    if (!there) {
      showLine('away', 'Not connected');
      retry = setTimeout(() => askAgain(whenKept), 5000);
      return;
    }
    hideLine('away');
    if (reading()) whenKept();
    else location.reload();
  }

  // ---- live updates (phone/events.go)
  // steady notes where what the owner looks at stands on the screen as a part
  // is drawn again: the field being typed in, or else the first thing shown.
  // It answers a function that scrolls the page by as far as that has moved,
  // which not every browser does itself (Safari does from version 27). A page
  // is scrolled by whole points, so what one scroll leaves over is kept for
  // the next (leftOver): the parts would add up to a page that drifts.
  const leftOver = new WeakMap();
  function steady(part) {
    const {top, bottom} = shown();
    const active = document.activeElement;
    let mark = null;
    if (active && active.matches('textarea, input, select') && !part.contains(active)) {
      const r = active.getBoundingClientRect();
      if (r.bottom > top && r.top < bottom) mark = active;
    }
    for (let y = top + 1; !mark && y < bottom; y += 8) {
      const at = document.elementFromPoint(window.innerWidth / 2, y);
      // In the part itself, what stands above it stays where it is.
      if (at && part.contains(at)) break;
      if (at && !at.contains(part)) mark = at;
    }
    if (!mark) return () => {};
    const stood = mark.getBoundingClientRect().top - (leftOver.get(mark) || 0);
    return () => {
      const moved = mark.getBoundingClientRect().top - stood;
      if (Math.abs(moved) > 0.5) window.scrollBy(0, Math.round(moved));
      const over = mark.getBoundingClientRect().top - stood;
      leftOver.set(mark, Math.abs(over) < 1 ? over : 0);
    };
  }

  // drawAgain puts a part in place, leaving open what was open in it
  // (details[data-key]) and the page where it is read, and wires its forms.
  function drawAgain(id, html) {
    const element = document.getElementById(id);
    if (!element || typeof html !== 'string') return;
    const putBack = steady(element);
    const open = new Set([...element.querySelectorAll('details[open][data-key]')].map((d) => d.dataset.key));
    element.innerHTML = html;
    breakPaths(element);
    for (const d of element.querySelectorAll('details[data-key]')) if (open.has(d.dataset.key)) d.open = true;
    for (const form of element.querySelectorAll('form')) wire(form);
    for (const field of element.querySelectorAll('textarea')) grow(field);
    element.dispatchEvent(new CustomEvent('kvit:drawn', {bubbles: true}));
    putBack();
  }
  api.drawAgain = drawAgain;

  let live = null;
  function follow() {
    if (!body.dataset.live || live) return;
    const source = new EventSource(body.dataset.live);
    live = source;
    // The browser makes a connection that drops again by itself, and gives up
    // one that is answered with an error, as while the app starts again.
    source.addEventListener('error', () => {
      if (source.readyState !== EventSource.CLOSED || live !== source) return;
      live = null;
      setTimeout(() => {
        if (document.visibilityState === 'visible') follow();
      }, 5000);
    });
    live.addEventListener('parts', (event) => {
      const data = JSON.parse(event.data);
      for (const [id, html] of Object.entries(data.parts || {})) drawAgain(id, html);
      if (data.query) {
        const url = new URL(body.dataset.live, location.href);
        for (const [key, value] of Object.entries(data.query)) url.searchParams.set(key, value);
        body.dataset.live = url.pathname + url.search;
      }
    });
    live.addEventListener('changed', () => {
      live.close();
      live = null;
      if (typing()) showChanged();
      else location.reload();
    });
  }
  function unfollow() {
    if (live) {
      live.close();
      live = null;
    }
  }
  follow();

  // ---- the tabs' counts
  // A page is drawn with the counts the app last knew; each count with an
  // address (data-count-from) asks for it again after the page is drawn, each
  // time it is shown again and every ten seconds while it is shown, one
  // asking at a time. A tab's own page has just drawn what its count counts.
  // An address that also says what waits (phone.Waiting) has the notifications
  // of the rest taken down and the number put on the app's icon.
  let counting = false;
  function countTabs() {
    if (counting) return;
    const counts = [...document.querySelectorAll('[data-count-from]')]
      .filter((count) => !count.closest('[aria-current="page"]'));
    if (counts.length === 0) return;
    counting = true;
    Promise.all(counts.map((count) => fetch(count.dataset.countFrom, {credentials: 'same-origin', cache: 'no-store'})
      .then((answer) => (answer.ok ? answer.json() : null))
      .then((answer) => {
        if (answer && typeof answer.count === 'number') count.textContent = answer.count > 0 ? `(${answer.count})` : '';
        if (answer) settle(answer);
      })
      .catch(() => {})))
      .finally(() => { counting = false; });
  }
  countTabs();
  setInterval(() => {
    if (document.visibilityState === 'visible') countTabs();
  }, 10000);

  // ---- a page with Refresh asks again while it is shown, unless the owner
  // is typing or has opened a fold, which the page drawn again would close
  const loaded = Date.now();
  const goOn = () => {
    countTabs();
    follow();
  };
  const reading = () => typing() || document.querySelector('details[open]') !== null;
  if (body.dataset.refresh) {
    setInterval(() => {
      if (document.visibilityState === 'visible' && line !== 'away' && !reading()) askAgain(goOn);
    }, 60000);
  }
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState !== 'visible') {
      unfollow();
      return;
    }
    drawAges();
    // A notification pressed to bring the app forward goes first.
    openPressed().then((went) => {
      if (went) return;
      const due = body.dataset.refresh && Date.now() - loaded > 30000 && !reading();
      if (due || line === 'away') askAgain(goOn);
      else goOn();
    });
  });

  // ---- ages: an age drawn in the page ("2m", from phone.Age) is written
  // again as it passes, and when the page is shown again
  api.ageWords = (ms) => {
    const minutes = Math.floor(ms / 60000);
    if (minutes < 1) return 'now';
    if (minutes < 60) return minutes + 'm';
    if (minutes < 24 * 60) return Math.floor(minutes / 60) + 'h';
    return Math.floor(minutes / (24 * 60)) + 'd';
  };
  function drawAges() {
    for (const each of document.querySelectorAll('time[data-age]')) {
      const since = Date.now() - Date.parse(each.dateTime);
      if (Number.isNaN(since)) continue;
      const words = api.ageWords(Math.max(0, since));
      if (each.textContent !== words) each.textContent = words;
    }
  }
  setInterval(() => {
    if (document.visibilityState === 'visible') drawAges();
  }, 20000);

  // ---- a text box grows with its words, up to the height base.css gives it:
  // by itself where the browser does that (field-sizing, Safari from 26.2),
  // and otherwise from here
  const growsItself = window.CSS && CSS.supports('field-sizing', 'content');
  function grow(field) {
    // One that is not shown is measured once it is typed in.
    if (growsItself || field.offsetHeight === 0) return;
    const at = window.scrollY;
    field.style.height = 'auto';
    field.style.height = field.scrollHeight + field.offsetHeight - field.clientHeight + 'px';
    if (window.scrollY !== at) window.scrollTo(window.scrollX, at);
  }
  if (!growsItself) {
    const all = () => document.querySelectorAll('textarea').forEach(grow);
    all();
    window.addEventListener('resize', all);
    for (const what of ['input', 'focusin']) {
      document.addEventListener(what, (event) => {
        if (event.target.tagName === 'TEXTAREA') grow(event.target);
      });
    }
  }

  // ---- notifications
  function keyBytes(base64) {
    const padded = (base64 + '='.repeat((4 - base64.length % 4) % 4)).replace(/-/g, '+').replace(/_/g, '/');
    return Uint8Array.from(atob(padded), (c) => c.charCodeAt(0));
  }

  async function subscribe() {
    const answer = await (await fetch('/notify/key', {credentials: 'same-origin'})).json();
    let subscription = await registration.pushManager.getSubscription();
    if (!subscription) {
      subscription = await registration.pushManager.subscribe({userVisibleOnly: true,
        applicationServerKey: keyBytes(answer.key)});
    }
    await fetch('/notify/subscribe', {method: 'POST', credentials: 'same-origin',
      headers: {'Content-Type': 'application/json'}, body: JSON.stringify({subscription: subscription.toJSON()})});
  }

  // Allow notifications ("allow-notifications" in the layout) shows while the
  // phone has not been asked; once allowed, a phone the app does not know as
  // subscribed is subscribed again.
  function setUpNotifications() {
    const panel = document.querySelector('.notify');
    if (!panel || !registration || !('PushManager' in window) || !('Notification' in window)) return;
    if (Notification.permission === 'granted') {
      if (panel.dataset.subscribed !== 'true') subscribe().catch(() => {});
      return;
    }
    if (Notification.permission === 'denied') return;
    panel.hidden = false;
    panel.querySelector('[data-notify]').addEventListener('click', async () => {
      const permission = await Notification.requestPermission();
      if (permission === 'granted') {
        await subscribe().catch(() => {});
        panel.hidden = true;
      }
    });
  }

  // A notification of what the page shows ([data-seen-tag]), or, on a page
  // that lists everything notifications are about (data-listing), of what no
  // row lists ([data-tag]) any more, is taken off the phone.
  function closeSeenNotifications() {
    if (!registration || !registration.getNotifications) return;
    const seen = new Set([...document.querySelectorAll('[data-seen-tag]')].map((each) => each.dataset.seenTag));
    const listed = new Set([...document.querySelectorAll('[data-tag]')].map((row) => row.dataset.tag));
    const listing = Boolean(body.dataset.listing);
    registration.getNotifications().then((list) => {
      for (const n of list) {
        if (seen.has(n.tag) || (listing && !listed.has(n.tag))) n.close();
      }
    }).catch(() => {});
  }

  // settle takes down the notifications of what no longer waits, and puts
  // the number that waits on the app's icon, from what the app says of it
  // (phone.Waiting): with a tab's count, or as it drew the page
  // (data-waiting). A notification sent after the app said it is left, and so
  // is one that came without its key.
  let settled = null;
  function settle(said) {
    if (typeof said.badge === 'number' && navigator.setAppBadge) {
      const put = said.badge > 0 ? navigator.setAppBadge(said.badge) : navigator.clearAppBadge();
      if (put) put.catch(() => {});
    }
    if (!Array.isArray(said.waiting) || (settled && said.at < settled.at)) return;
    settled = said;
    closeSettled();
  }
  function closeSettled() {
    if (!settled || !registration || !registration.getNotifications) return;
    const {waiting, at} = settled;
    registration.getNotifications().then((list) => {
      for (const n of list) {
        const of = n.data || {};
        if (of.key && of.sent < at && !waiting.includes(of.key)) n.close();
      }
    }).catch(() => {});
  }
  if (body.dataset.waiting) settle(JSON.parse(body.dataset.waiting));
})();
