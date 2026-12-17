// kvit-ui's script for an app's phone pages (phone/static/base.js), which
// every page has before the app's own (/app.js). Every page works without
// it; it adds what a page alone cannot do: going where a pressed
// notification says, keeping what is typed until it is sent, showing a
// press at once, making the phone's pictures into PNGs before they are
// sent, scrolling to a question or the message box, live updates, the tabs'
// counts, asking again while a list is shown, and Allow notifications.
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
// and a part drawn again sends the event 'kvit:drawn' from its element, for
// an app that finishes drawing it (maths, diagrams).
'use strict';

(function () {
  const body = document.body;
  const api = {};
  window.kvitPhone = api;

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
      setUpNotifications();
    }).catch(() => {});
  }

  // ---- drafts: what is typed in a form (data-draft) is kept, field by field
  // (data-draft-field), until the page that answers it names the draft to
  // forget (data-clear-draft)
  const draftKey = (form, field) => 'draft:' + form.dataset.draft + ':' + field.dataset.draftField;
  const cleared = body.dataset.clearDraft;
  if (cleared) {
    for (let i = localStorage.length - 1; i >= 0; i--) {
      const key = localStorage.key(i);
      if (key && key.startsWith('draft:' + cleared + ':')) localStorage.removeItem(key);
    }
  }
  for (const form of document.querySelectorAll('form[data-draft]')) {
    for (const field of form.querySelectorAll('[data-draft-field]')) {
      const kept = localStorage.getItem(draftKey(form, field));
      if (kept && !field.value) field.value = kept;
      field.addEventListener('input', () => {
        if (field.value) localStorage.setItem(draftKey(form, field), field.value);
        else localStorage.removeItem(draftKey(form, field));
      });
    }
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
  // wait. A disabled button is not sent with its form, so one that means
  // something leaves its name and value behind in a field. A press may stand
  // outside its form, naming it (form="…").
  function busy(form, on, pressed) {
    const buttons = [...form.elements].filter((each) => each.matches('button[type="submit"]'));
    const button = pressed || buttons[0];
    if (!button) return;
    if (on) {
      button.dataset.words = button.textContent;
      if (button.dataset.busy) button.textContent = button.dataset.busy;
      if (button.name) {
        const kept = document.createElement('input');
        kept.type = 'hidden';
        kept.name = button.name;
        kept.value = button.value;
        kept.dataset.pressed = '1';
        form.append(kept);
      }
      for (const each of buttons) each.disabled = true;
    } else {
      button.textContent = button.dataset.words || button.textContent;
      for (const kept of form.querySelectorAll('[data-pressed]')) kept.remove();
      for (const each of buttons) each.disabled = false;
    }
  }

  // wire readies a form that posts: its pictures, its press, and sending it
  // once. A form drawn again by live updates is wired as it arrives.
  function wire(form) {
    // A search only asks for another page.
    if (form.method !== 'post' || form.dataset.wired) return;
    form.dataset.wired = '1';
    keepChosen(form);
    form.addEventListener('submit', async (event) => {
      if (form.dataset.sending) {
        event.preventDefault();
        return;
      }
      const pressed = event.submitter;
      const files = form.querySelector('input[type="file"]');
      const pictures = (chosen.get(form) || []).map((picture) => picture.file);
      if (!files || pictures.length === 0) {
        form.dataset.sending = '1';
        busy(form, true, pressed);
        return;
      }
      event.preventDefault();
      form.dataset.sending = '1';
      busy(form, true, pressed);
      try {
        const data = new FormData(form);
        data.delete(files.name);
        let n = 0;
        for (const file of pictures) {
          n++;
          const png = await asPNG(file);
          if (png) data.append(files.name, png, 'picture-' + n + '.png');
        }
        const response = await fetch(form.action, {method: 'POST', body: data, credentials: 'same-origin'});
        location.href = response.url;
      } catch (e) {
        delete form.dataset.sending;
        busy(form, false, pressed);
        body.classList.remove('leaving');
        showChanged('Not sent · check the connection');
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
    if (!event.persisted || !body.dataset.again) return;
    if (typing()) showChanged();
    else location.reload();
  });

  // ---- the question a page asks (form[data-question]), or its message box
  // (form[data-message]), stands under what it answers, which can be long.
  // The page opens scrolled to it, with its foot at the foot of the screen so
  // that the end of what is above shows, and while it is off the screen a
  // press ([data-go-to]) goes back to it.
  const question = document.querySelector('form[data-question]');
  const messageBox = document.querySelector('form[data-message]');
  const answerPlace = question || messageBox;
  const answerPress = document.querySelector('[data-go-to]');
  if (answerPlace) {
    const topBar = document.querySelector('.bar');
    const tabs = document.querySelector('.tabs');
    const gap = 12;
    // How much of the question or box shows before the press to it is put away.
    const enough = 40;
    // shown is the part of the screen the page's bars leave the page.
    const shown = () => ({
      top: topBar ? topBar.getBoundingClientRect().bottom : 0,
      bottom: tabs ? tabs.getBoundingClientRect().top : window.innerHeight,
    });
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
    const navigation = performance.getEntriesByType ? performance.getEntriesByType('navigation')[0] : null;
    const opened = !navigation || navigation.type === 'navigate';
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

  // ---- whether the owner is typing, and the line that says the page changed
  const changedBar = document.querySelector('.changed');
  const typingChecks = [];
  api.whileTyping = (check) => typingChecks.push(check);

  function typing() {
    const active = document.activeElement;
    if (active && (active.tagName === 'TEXTAREA' || active.tagName === 'INPUT')) return true;
    for (const field of document.querySelectorAll('textarea')) if (field.value) return true;
    return typingChecks.some((check) => check());
  }
  api.typing = typing;

  function showChanged(words) {
    if (!changedBar) return;
    if (words) changedBar.firstChild.textContent = words + ' ';
    changedBar.hidden = false;
  }
  api.showChanged = showChanged;

  // ---- live updates (phone/events.go)
  // drawAgain puts a part in place, leaving open what was open in it
  // (details[data-key]), and wires its forms.
  function drawAgain(id, html) {
    const element = document.getElementById(id);
    if (!element || typeof html !== 'string') return;
    const open = new Set([...element.querySelectorAll('details[open][data-key]')].map((d) => d.dataset.key));
    element.innerHTML = html;
    for (const d of element.querySelectorAll('details[data-key]')) if (open.has(d.dataset.key)) d.open = true;
    for (const form of element.querySelectorAll('form')) wire(form);
    element.dispatchEvent(new CustomEvent('kvit:drawn', {bubbles: true}));
  }
  api.drawAgain = drawAgain;

  let live = null;
  function follow() {
    if (!body.dataset.live || live) return;
    live = new EventSource(body.dataset.live);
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
  const reading = () => typing() || document.querySelector('details[open]') !== null;
  if (body.dataset.refresh) {
    setInterval(() => {
      if (document.visibilityState === 'visible' && !reading()) location.reload();
    }, 60000);
  }
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState !== 'visible') {
      unfollow();
      return;
    }
    // A notification pressed to bring the app forward goes first.
    openPressed().then((went) => {
      if (went) return;
      if (body.dataset.refresh && Date.now() - loaded > 30000 && !reading()) {
        location.reload();
        return;
      }
      countTabs();
      follow();
    });
  });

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
})();
