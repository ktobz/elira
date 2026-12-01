"use strict";

const API = "/v1";
const OUTBOX_KEY = "elira.outbox";

const state = {
  deviceId: localStorage.getItem("elira.device") || createDeviceId(),
  access: localStorage.getItem("elira.access") || null,
  refresh: localStorage.getItem("elira.refresh") || null,
  user: safeJson(localStorage.getItem("elira.user")),
  profile: null,
  cards: [],
  matches: [],
  conversations: [],
  blocked: [],
  subscription: null,
  activeConv: null,
  messages: [],
  lastSeq: 0,
  ws: null,
  wsTimer: null,
  authMode: "login",
  currency: localStorage.getItem("elira.currency") || "USD",
  radius: 25,
  verifiedOnly: false,
  pendingMatch: null,
  reportConv: null,
  paused: false,
  toastTimer: null,
  refreshTimer: null,
};

function createDeviceId() {
  const id = crypto.randomUUID ? crypto.randomUUID() : String(Date.now()) + Math.random().toString(16);
  localStorage.setItem("elira.device", id);
  return id;
}

function safeJson(raw) {
  try { return raw ? JSON.parse(raw) : null; } catch { return null; }
}

const $ = (sel) => document.querySelector(sel);
const $$ = (sel) => Array.from(document.querySelectorAll(sel));

function esc(value) {
  return String(value == null ? "" : value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function toast(message, ms = 3600) {
  const node = $("#toast");
  node.textContent = message;
  node.hidden = false;
  clearTimeout(state.toastTimer);
  state.toastTimer = setTimeout(() => { node.hidden = true; }, ms);
}

function saveTokens(tokens) {
  if (!tokens) return;
  state.access = tokens.access_token || state.access;
  state.refresh = tokens.refresh_token || state.refresh;
  if (state.access) localStorage.setItem("elira.access", state.access);
  if (state.refresh) localStorage.setItem("elira.refresh", state.refresh);
}

function saveUser(user) {
  state.user = user;
  if (user) localStorage.setItem("elira.user", JSON.stringify(user));
}

function clearSession() {
  state.access = null;
  state.refresh = null;
  state.user = null;
  state.profile = null;
  state.cards = [];
  state.matches = [];
  state.conversations = [];
  state.subscription = null;
  state.activeConv = null;
  state.messages = [];
  state.lastSeq = 0;
  localStorage.removeItem("elira.access");
  localStorage.removeItem("elira.refresh");
  localStorage.removeItem("elira.user");
  if (state.ws) { try { state.ws.close(); } catch {} state.ws = null; }
  clearTimeout(state.wsTimer);
}

async function api(path, options = {}) {
  const { method = "GET", body, auth = true, retry = true, headers = {} } = options;
  const h = { Accept: "application/json", "X-Device-ID": state.deviceId, ...headers };
  if (auth && state.access) h.Authorization = "Bearer " + state.access;
  if (body !== undefined) h["Content-Type"] = "application/json";

  let res;
  try {
    res = await fetch(API + path, {
      method,
      headers: h,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch (err) {
    const error = new Error("You are offline. Check your connection and try again.");
    error.code = "offline";
    throw error;
  }

  if (res.status === 401 && auth && retry && state.refresh) {
    const refreshed = await refreshTokens();
    if (refreshed) {
      try { return await api(path, { ...options, retry: false }); } catch (err) { throw err; }
    }
  }

  const raw = await res.text();
  let data = null;
  try { data = raw ? JSON.parse(raw) : null; } catch { data = raw; }

  if (!res.ok) {
    const envelope = data && data.error ? data.error : null;
    const error = new Error((envelope && envelope.message) || "Request failed. Please try again.");
    error.code = envelope ? envelope.code : "error";
    error.status = res.status;
    throw error;
  }
  return data;
}

async function refreshTokens() {
  if (!state.refresh) return false;
  try {
    const res = await fetch(API + "/auth/refresh", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Device-ID": state.deviceId },
      body: JSON.stringify({ refresh_token: state.refresh }),
    });
    if (!res.ok) return false;
    const data = await res.json();
    saveTokens(data.tokens);
    return Boolean(data.tokens && data.tokens.access_token);
  } catch {
    return false;
  }
}

/* ---------------- auth ---------------- */

function bindAuth() {
  $$("[data-auth]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.authMode = btn.dataset.auth;
      $$("[data-auth]").forEach((b) => b.classList.toggle("active", b === btn));
      $("#birthdate-field").hidden = state.authMode !== "register";
      $("#auth-submit").textContent = state.authMode === "register" ? "Create verified account" : "Sign in";
    });
  });

  $("#auth-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    const form = new FormData(event.target);
    const errorNode = $("#auth-error");
    errorNode.hidden = true;
    const submit = $("#auth-submit");
    submit.disabled = true;
    const original = submit.textContent;
    submit.textContent = "One moment…";
    try {
      const email = String(form.get("email") || "").trim();
      const password = String(form.get("password") || "");
      let payload;
      if (state.authMode === "register") {
        const birthdate = String(form.get("birthdate") || "").trim();
        if (!birthdate) throw new Error("Please add your birthdate.");
        payload = await api("/auth/register", {
          method: "POST", auth: false,
          body: { email, password, birthdate },
        });
      } else {
        payload = await api("/auth/login", {
          method: "POST", auth: false,
          body: { email, password },
        });
      }
      saveTokens(payload.tokens);
      saveUser(payload.user);
      event.target.reset();
      await loadApp();
    } catch (err) {
      errorNode.textContent = err.message;
      errorNode.hidden = false;
    } finally {
      submit.disabled = false;
      submit.textContent = original;
    }
  });

  $("#demo-login").addEventListener("click", async () => {
    try {
      const payload = await api("/auth/login", { method: "POST", auth: false, body: { email: "demo.viewer@elira.dev", password: "demo-password-123" } });
      saveTokens(payload.tokens);
      saveUser(payload.user);
      await loadApp();
    } catch (err) { toast(err.message); }
  });

  $("#signout-btn").addEventListener("click", async () => {
    try {
      if (state.refresh) {
        await api("/auth/logout", { method: "POST", body: { refresh_token: state.refresh } });
      }
    } catch {}
    clearSession();
    showAuth();
  });
}

function showAuth() {
  $("#auth-view").hidden = false;
  $("#app-view").hidden = true;
  $("#main-nav").hidden = true;
  $("#signout-btn").hidden = true;
  $("#header-note").hidden = false;
}

async function loadApp() {
  $("#auth-view").hidden = true;
  $("#app-view").hidden = false;
  $("#main-nav").hidden = false;
  $("#signout-btn").hidden = false;
  $("#header-note").hidden = true;

  try {
    state.profile = await api("/profile");
  } catch (err) {
    if (err.status === 401) { clearSession(); showAuth(); return; }
    state.profile = null;
  }
  $("#profile-banner").hidden = Boolean(state.profile);
  fillProfileForm();
  connectWs();
  await Promise.allSettled([loadDiscovery(), loadConnections(), loadSubscription(), loadSafeData()]);
  routeFromHash(true);
}

/* ---------------- routing ---------------- */

const ROUTES = ["discover", "connections", "membership", "safety", "settings"];

function setRoute(name) {
  if (!state.access) { showAuth(); return; }
  if (!ROUTES.includes(name)) name = "discover";
  ROUTES.forEach((route) => { $("#route-" + route).hidden = route !== name; });
  $$("#main-nav .nav-link").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.route === name);
  });
  if (location.hash !== "#" + name) location.hash = name;
  if (name === "connections") loadConnections();
  if (name === "membership") loadSubscription();
  if (name === "safety") loadSafeData();
  if (name === "settings") loadSettings();
  if (name === "discover") loadDiscovery();
}

function routeFromHash(initial = false) {
  const name = (location.hash || "#discover").replace("#", "") || "discover";
  if (!state.access) { showAuth(); return; }
  setRoute(name);
}

function bindNav() {
  $$("#main-nav .nav-link").forEach((btn) => {
    btn.addEventListener("click", () => setRoute(btn.dataset.route));
  });
  window.addEventListener("hashchange", () => routeFromHash());
  $("#banner-profile-btn").addEventListener("click", () => setRoute("settings"));
}

/* ---------------- discovery ---------------- */

function bindDiscover() {
  const radius = $("#radius");
  radius.value = state.radius;
  updateRadiusLabel();
  radius.addEventListener("input", updateRadiusLabel);
  radius.addEventListener("change", () => { state.radius = Number(radius.value); loadDiscovery(); });
  $("#verified-only").addEventListener("change", (e) => {
    state.verifiedOnly = e.target.checked;
    loadDiscovery();
  });
  $("#refresh-discovery").addEventListener("click", loadDiscovery);
  $("#widen-filters").addEventListener("click", () => {
    state.radius = 100;
    state.verifiedOnly = false;
    $("#radius").value = 100;
    $("#verified-only").checked = false;
    updateRadiusLabel();
    loadDiscovery();
  });
  $("#seed-btn").addEventListener("click", seedDemo);

  $("#discovery-grid").addEventListener("click", (event) => {
    const actionBtn = event.target.closest("[data-act]");
    if (actionBtn) {
      event.stopPropagation();
      const card = state.cards.find((c) => c.user_id === actionBtn.dataset.id);
      if (card) act(card, actionBtn.dataset.act);
      return;
    }
    const cardEl = event.target.closest("[data-card]");
    if (cardEl) {
      const card = state.cards.find((c) => c.user_id === cardEl.dataset.card);
      if (card) openProfileModal(card);
    }
  });
}

function updateRadiusLabel() {
  $("#radius-label").textContent = $("#radius").value + " km";
}

async function loadDiscovery() {
  if (!state.access) return;
  const grid = $("#discovery-grid");
  const empty = $("#discovery-empty");
  if (!state.profile) {
    grid.innerHTML = "";
    empty.hidden = false;
    empty.querySelector("h2").textContent = "Complete your profile first";
    empty.querySelector("p").textContent = "Add a name, city and photo so members can meet the real you. Discover unlocks immediately after.";
    return;
  }
  grid.innerHTML = '<div class="skeleton card-skeleton"></div>'.repeat(3);
  empty.hidden = true;

  const params = new URLSearchParams({
    radius_km: String(state.radius),
    min_age: "18",
    max_age: "60",
    limit: "7",
  });
  if (state.verifiedOnly) params.set("verified", "true");

  try {
    const data = await api("/discovery?" + params.toString());
    state.cards = data.data || [];
    renderDiscovery();
  } catch (err) {
    grid.innerHTML = "";
    empty.hidden = false;
    empty.querySelector("h2").textContent = "We could not load Discover";
    empty.querySelector("p").textContent = err.message;
  }
}

function renderDiscovery() {
  const grid = $("#discovery-grid");
  const empty = $("#discovery-empty");
  grid.innerHTML = "";
  if (!state.cards.length) {
    empty.hidden = false;
    empty.querySelector("h2").textContent = "That is today’s set";
    empty.querySelector("p").textContent = "We introduce a small number of considered matches each day. Widen your filters, or add demo members to explore the flow.";
    return;
  }
  empty.hidden = true;
  grid.innerHTML = state.cards.map(cardMarkup).join("");
}

function cardMarkup(card) {
  const photo = card.photo_urls && card.photo_urls[0];
  const tags = (card.interests || []).slice(0, 2).map((tag) => `<span class="pill">${esc(tag)}</span>`).join("");
  return `
    <article class="profile-card" data-card="${esc(card.user_id)}" tabindex="0" aria-label="${esc(card.display_name)}">
      ${photo ? `<img src="${esc(photo)}" alt="${esc(card.display_name)}" loading="lazy" />` : '<div style="height:100%;background:linear-gradient(160deg,#E8EDE3,#DCDAD5)"></div>'}
      <div class="scrim"></div>
      <div class="card-actions">
        <button class="card-action" data-act="pass" data-id="${esc(card.user_id)}" aria-label="Pass">✕</button>
        <button class="card-action like" data-act="like" data-id="${esc(card.user_id)}" aria-label="Like">♥</button>
      </div>
      <div class="card-top">
        ${card.online ? '<span class="badge-online">● Active</span>' : ""}
        ${card.verified ? '<span class="pill pill-olive">✓ Verified</span>' : ""}
      </div>
      <div class="card-body">
        <h3>${esc(card.display_name)} <span>${card.age}</span></h3>
        <p>${esc(intentLabel(card.intent))} · ${esc(distanceLabel(card.distance_km))}</p>
        <div class="tags" style="display:flex;gap:6px;margin-top:8px;flex-wrap:wrap">${tags}</div>
      </div>
    </article>`;
}

function intentLabel(intent) {
  if (!intent) return "Open to connection";
  const map = {
    long_term: "Seeking a long-term partner",
    friendship: "Seeking genuine friendship",
    short_term: "Open to something casual",
  };
  return map[intent] || intent;
}

function distanceLabel(km) {
  const n = Number(km) || 0;
  return n < 1 ? "Less than 1 km away" : `${Math.round(n)} km away`;
}

async function act(card, action) {
  try {
    const result = await api("/interactions", {
      method: "POST",
      body: {
        target_id: card.user_id,
        action,
        idempotency_key: crypto.randomUUID(),
      },
    });
    state.cards = state.cards.filter((c) => c.user_id !== card.user_id);
    renderDiscovery();
    if (result.matched && result.conversation_id) {
      openMatchModal(result, card);
    } else if (action !== "pass") {
      toast("Your interest was sent.");
    }
    loadConnections();
  } catch (err) {
    toast(err.message);
  }
}

async function seedDemo() {
  const hint = $("#seed-hint");
  hint.textContent = "Adding demo members…";
  try {
    await api("/dev/seed", { method: "POST", headers: { "X-Admin-Token": "dev-admin-token" } });
    hint.textContent = "Demo members added. Refreshing…";
    await loadDiscovery();
    await loadConnections();
    hint.textContent = "Demo members are for local development only.";
  } catch (err) {
    hint.textContent = "Seed unavailable here. Run `go run ./cmd/seed` in the backend, then refresh.";
    toast(err.message);
  }
}

function openProfileModal(card) {
  const photo = (card.photo_urls && card.photo_urls[0]) || "";
  const tags = (card.interests || []).map((tag) => `<span class="pill">${esc(tag)}</span>`).join("");
  $("#profile-modal-body").innerHTML = `
    ${photo ? `<div class="gallery"><img src="${esc(photo)}" alt="${esc(card.display_name)}" /></div>` : '<div class="gallery"></div>'}
    <div class="detail">
      <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">
        <h2 style="font-family:var(--font-serif);font-size:30px">${esc(card.display_name)} <span>${card.age}</span></h2>
        ${card.verified ? '<span class="pill pill-olive">✓ Verified</span>' : ""}
      </div>
      <p class="muted small">${esc(intentLabel(card.intent))} · ${esc(card.city || "")} · ${esc(distanceLabel(card.distance_km))}</p>
      <p style="font-size:14px;line-height:1.65;color:var(--ink)">${esc(card.bio || "No bio yet.")}</p>
      <div class="tags">${tags}</div>
      <div class="actions">
        <button class="btn btn-quiet" data-modal-act="pass">Pass</button>
        <button class="btn btn-primary" data-modal-act="like">Like</button>
      </div>
      <button class="btn btn-quiet btn-block" data-modal-act="report">Report or block</button>
    </div>`;
  const body = $("#profile-modal-body");
  body.querySelector('[data-modal-act="pass"]').onclick = () => { closeModal("profile-modal"); act(card, "pass"); };
  body.querySelector('[data-modal-act="like"]').onclick = () => { closeModal("profile-modal"); act(card, "like"); };
  body.querySelector('[data-modal-act="report"]').onclick = () => {
    closeModal("profile-modal");
    state.activeConv = null;
    setRoute("safety");
    setTimeout(() => preselectReportTarget(card.user_id), 30);
  };
  openModal("profile-modal");
}

function openMatchModal(result, card) {
  state.pendingMatch = {
    conversationId: result.conversation_id,
    name: card.display_name,
    photo: (card.photo_urls && card.photo_urls[0]) || "",
    otherUserId: card.user_id,
  };
  $("#match-title").textContent = `You and ${card.display_name}`;
  $("#match-avatars").innerHTML = `
    <div class="ring">${state.pendingMatch.photo ? `<img src="${esc(state.pendingMatch.photo)}" alt="${esc(card.display_name)}" />` : esc(card.display_name.slice(0, 1))}</div>
    <div class="ring">You</div>`;
  openModal("match-modal");
}

function bindModals() {
  $$(".modal-close, [data-close]").forEach((btn) => {
    btn.addEventListener("click", () => closeModal(btn.dataset.close));
  });
  $$(".modal-backdrop").forEach((backdrop) => {
    backdrop.addEventListener("click", (event) => {
      if (event.target === backdrop) backdrop.hidden = true;
    });
  });
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      $$(".modal-backdrop").forEach((m) => (m.hidden = true));
    }
  });
  $("#match-chat").addEventListener("click", () => {
    closeModal("match-modal");
    if (state.pendingMatch) {
      openChat({
        id: state.pendingMatch.conversationId,
        name: state.pendingMatch.name,
        photo: state.pendingMatch.photo,
        otherUserId: state.pendingMatch.otherUserId,
      });
    }
  });
}

function openModal(id) { $("#" + id).hidden = false; }
function closeModal(id) { if (id) $("#" + id).hidden = true; }

/* ---------------- connections ---------------- */

function bindConnections() {
  $("#connection-search").addEventListener("input", renderConnections);
}

async function loadConnections() {
  if (!state.access) return;
  try {
    const [matches, conversations] = await Promise.all([api("/matches"), api("/conversations")]);
    state.matches = matches.data || [];
    state.conversations = conversations.data || [];
    renderConnections();
  } catch (err) {
    if (err.status === 401) { clearSession(); showAuth(); return; }
    $("#matches-rail").innerHTML = `<p class="fineprint">${esc(err.message)}</p>`;
  }
}

function renderConnections() {
  const query = ($("#connection-search").value || "").toLowerCase();
  const matches = state.matches.filter((m) => m.display_name.toLowerCase().includes(query));
  const conversations = state.conversations.filter((c) => c.display_name.toLowerCase().includes(query));

  $("#matches-rail").innerHTML = matches.length
    ? matches.map((m) => {
        const msLeft = new Date(m.expires_at).getTime() - Date.now();
        const hours = Math.max(0, Math.ceil(msLeft / 3600000));
        return `
          <div class="match-tile" data-match="${esc(m.conversation_id)}">
            ${m.photo_url ? `<img src="${esc(m.photo_url)}" alt="${esc(m.display_name)}" />` : '<div class="avatar-fallback" style="width:58px;height:58px;border-radius:50%;margin-bottom:26px"></div>'}
            <div class="name">${esc(m.display_name)}</div>
            <div class="time ${hours <= 6 ? "urgent" : ""}">${hours <= 0 ? "Window closed" : hours + " h left"}</div>
          </div>`;
      }).join("")
    : '<p class="fineprint">No matches yet. Mutual interest opens a 48-hour window here.</p>';

  $("#conversation-list").innerHTML = conversations.length
    ? conversations.map((c) => {
        const when = c.last_message_at ? relativeTime(c.last_message_at) : "";
        return `
          <div class="conv-row" data-conv="${esc(c.id)}">
            ${c.photo_url ? `<img src="${esc(c.photo_url)}" alt="${esc(c.display_name)}" />` : '<div class="avatar-fallback"></div>'}
            <div class="conv-main">
              <div class="conv-top"><strong>${esc(c.display_name)}</strong><span class="when">${esc(when)}</span></div>
              <div class="preview">${esc(c.last_message || "Say something considered…")}</div>
            </div>
            ${c.unread_count > 0 ? `<span class="unread">${c.unread_count}</span>` : ""}
          </div>`;
      }).join("")
    : '<p class="fineprint">Conversations appear once you match and write.</p>';

  $$("#matches-rail [data-match]").forEach((tile) => {
    tile.addEventListener("click", () => {
      const conv = state.conversations.find((c) => c.id === tile.dataset.match);
      const match = state.matches.find((m) => m.conversation_id === tile.dataset.match);
      if (!match) return;
      openChat({
        id: match.conversation_id,
        name: match.display_name,
        photo: match.photo_url,
        otherUserId: match.other_user_id,
        expiresAt: match.expires_at,
        unread: conv ? conv.unread_count : 0,
      });
    });
  });

  $$("#conversation-list [data-conv]").forEach((row) => {
    row.addEventListener("click", () => {
      const conv = state.conversations.find((c) => c.id === row.dataset.conv);
      if (!conv) return;
      openChat({
        id: conv.id,
        name: conv.display_name,
        photo: conv.photo_url,
        otherUserId: conv.other_user_id,
        expiresAt: conv.expires_at,
        unread: conv.unread_count,
      });
    });
  });
}

function relativeTime(iso) {
  const date = new Date(iso);
  const diff = Date.now() - date.getTime();
  if (diff < 60000) return "now";
  if (diff < 3600000) return Math.floor(diff / 60000) + "m";
  if (diff < 86400000) return date.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
  return date.toLocaleDateString([], { month: "short", day: "numeric" });
}

function bindChat() {
  $("#chat-back").addEventListener("click", closeChat);
  $("#chat-safety").addEventListener("click", () => {
    const conv = state.activeConv;
    closeChat();
    setRoute("safety");
    if (conv) {
      state.reportConv = conv;
      setTimeout(() => preselectReportTarget(conv.otherUserId), 30);
    }
  });
  $("#chat-form").addEventListener("submit", (event) => {
    event.preventDefault();
    sendMessage();
  });
  $("#chat-input").addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      sendMessage();
    }
  });
}

async function openChat(conv) {
  state.activeConv = conv;
  state.messages = [];
  state.lastSeq = 0;
  $("#chat-panel").hidden = false;
  $("#chat-name").textContent = conv.name;
  $("#chat-status").textContent = "Verified member · safe space";
  $("#chat-avatar").src = conv.photo || "";
  $("#chat-avatar").style.display = conv.photo ? "block" : "none";
  $("#chat-messages").innerHTML = '<p class="chat-empty">Loading conversation…</p>';
  try {
    const data = await api(`/conversations/${conv.id}/messages?limit=50`);
    state.messages = data.data || [];
    state.lastSeq = state.messages.reduce((max, m) => Math.max(max, m.seq), 0);
    renderMessages();
    markRead();
  } catch (err) {
    $("#chat-messages").innerHTML = `<p class="chat-empty">${esc(err.message)}</p>`;
  }
  await flushOutbox();
  $("#chat-input").focus();
}

function closeChat() {
  $("#chat-panel").hidden = true;
  state.activeConv = null;
  state.messages = [];
  state.lastSeq = 0;
}

function renderMessages() {
  const box = $("#chat-messages");
  if (!state.messages.length) {
    box.innerHTML = '<p class="chat-empty">A considered beginning. Mention something specific from their profile — thoughtful first notes get thoughtful replies.</p>';
    return;
  }
  const mine = state.user ? state.user.id : "";
  box.innerHTML = state.messages.map((m) => {
    const out = m.sender_id === mine;
    const time = new Date(m.created_at).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
    let tick = "";
    if (out) {
      if (m.failed) tick = '<span class="retry" data-retry="' + esc(m.client_msg_id) + '">Retry</span>';
      else if (m.pending) tick = "◷";
      else if (m.read_at) tick = "✓✓";
      else tick = "✓";
    }
    return `<div class="bubble ${out ? "out" : "in"} ${m.failed ? "failed" : ""}">
      ${esc(m.body || (m.content_type === "voice" ? "Voice note" : m.content_type === "image" ? "Photo" : ""))}
      <span class="meta">${time} ${tick}</span>
    </div>`;
  }).join("");
  $$("#chat-messages [data-retry]").forEach((node) => {
    node.addEventListener("click", () => retryQueued(node.dataset.retry));
  });
  box.scrollTop = box.scrollHeight;
}

function markRead() {
  if (!state.activeConv || !state.lastSeq) return;
  api(`/conversations/${state.activeConv.id}/read`, {
    method: "POST",
    body: { up_to_seq: state.lastSeq },
  }).catch(() => {});
}

function getOutbox() {
  return safeJson(localStorage.getItem(OUTBOX_KEY)) || [];
}
function setOutbox(items) {
  localStorage.setItem(OUTBOX_KEY, JSON.stringify(items));
}

async function sendMessage() {
  const input = $("#chat-input");
  const text = input.value.trim();
  if (!text || !state.activeConv) return;
  const convId = state.activeConv.id;
  const clientMsgId = crypto.randomUUID();
  const outbox = getOutbox();
  outbox.push({ conversationId: convId, clientMsgId, body: text });
  setOutbox(outbox);

  input.value = "";
  state.messages.push({
    id: "local-" + clientMsgId,
    conversation_id: convId,
    sender_id: state.user ? state.user.id : "",
    client_msg_id: clientMsgId,
    seq: state.lastSeq + 1,
    content_type: "text",
    body: text,
    created_at: new Date().toISOString(),
    pending: true,
  });
  renderMessages();

  try {
    const data = await api(`/conversations/${convId}/messages`, {
      method: "POST",
      body: { client_msg_id: clientMsgId, content_type: "text", body: text },
    });
    removeFromOutbox(clientMsgId);
    replaceLocal(clientMsgId, data.message);
  } catch (err) {
    const index = state.messages.findIndex((m) => m.client_msg_id === clientMsgId);
    if (index >= 0) { state.messages[index].pending = false; state.messages[index].failed = true; }
    renderMessages();
    toast("Message saved on this device. It will retry when the connection returns.");
  }
}

function replaceLocal(clientMsgId, message) {
  const index = state.messages.findIndex((m) => m.client_msg_id === clientMsgId);
  if (index >= 0) state.messages[index] = message;
  state.lastSeq = Math.max(state.lastSeq, message.seq || 0);
  state.messages.sort((a, b) => a.seq - b.seq);
  renderMessages();
  markRead();
}

function removeFromOutbox(clientMsgId) {
  setOutbox(getOutbox().filter((item) => item.clientMsgId !== clientMsgId));
}

async function flushOutbox() {
  const items = getOutbox();
  if (!items.length) return;
  const remaining = [];
  for (const item of items) {
    try {
      await api(`/conversations/${item.conversationId}/messages`, {
        method: "POST",
        body: { client_msg_id: item.clientMsgId, content_type: "text", body: item.body },
      });
      if (state.activeConv && state.activeConv.id === item.conversationId) {
        const index = state.messages.findIndex((m) => m.client_msg_id === item.clientMsgId);
        if (index >= 0) {
          state.messages[index].pending = false;
          state.messages[index].failed = false;
        }
      }
    } catch {
      remaining.push(item);
    }
  }
  setOutbox(remaining);
  if (state.activeConv) renderMessages();
}

async function retryQueued(clientMsgId) {
  const items = getOutbox();
  const item = items.find((i) => i.clientMsgId === clientMsgId);
  if (!item) return;
  const index = state.messages.findIndex((m) => m.client_msg_id === clientMsgId);
  if (index >= 0) { state.messages[index].failed = false; state.messages[index].pending = true; renderMessages(); }
  try {
    const data = await api(`/conversations/${item.conversationId}/messages`, {
      method: "POST",
      body: { client_msg_id: item.clientMsgId, content_type: "text", body: item.body },
    });
    removeFromOutbox(clientMsgId);
    replaceLocal(clientMsgId, data.message);
  } catch (err) {
    const i = state.messages.findIndex((m) => m.client_msg_id === clientMsgId);
    if (i >= 0) { state.messages[i].failed = true; state.messages[i].pending = false; }
    renderMessages();
    toast(err.message);
  }
}

/* ---------------- websocket ---------------- */

function connectWs() {
  if (!state.access) return;
  try {
    if (state.ws && (state.ws.readyState === WebSocket.OPEN || state.ws.readyState === WebSocket.CONNECTING)) return;
    const proto = location.protocol === "https:" ? "wss" : "ws";
    const ws = new WebSocket(`${proto}://${location.host}/v1/ws?token=${encodeURIComponent(state.access)}`);
    state.ws = ws;
    ws.onopen = () => {
      if (state.activeConv) syncActive();
    };
    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (data.type === "message.created" && data.message) handleWsMessage(data.message);
      } catch {}
    };
    ws.onclose = () => {
      state.ws = null;
      clearTimeout(state.wsTimer);
      state.wsTimer = setTimeout(connectWs, 2500);
    };
    ws.onerror = () => { try { ws.close(); } catch {} };
  } catch {
    clearTimeout(state.wsTimer);
    state.wsTimer = setTimeout(connectWs, 3000);
  }
}

function handleWsMessage(message) {
  if (!state.activeConv || message.conversation_id !== state.activeConv.id) {
    loadConnections();
    return;
  }
  if (state.messages.some((m) => m.id === message.id)) return;
  const localIndex = state.messages.findIndex((m) => m.client_msg_id === message.client_msg_id);
  if (localIndex >= 0) {
    state.messages[localIndex] = message;
  } else {
    state.messages.push(message);
  }
  state.lastSeq = Math.max(state.lastSeq, message.seq);
  state.messages.sort((a, b) => a.seq - b.seq);
  renderMessages();
  markRead();
}

async function syncActive() {
  if (!state.activeConv) return;
  try {
    const data = await api(`/messages/sync?conversation_id=${state.activeConv.id}&after_seq=${state.lastSeq}`);
    const incoming = data.messages || [];
    if (!incoming.length) return;
    const ids = new Set(state.messages.map((m) => m.id));
    incoming.forEach((m) => { if (!ids.has(m.id)) state.messages.push(m); });
    state.lastSeq = Math.max(state.lastSeq, ...incoming.map((m) => m.seq), data.last_seq || 0);
    state.messages.sort((a, b) => a.seq - b.seq);
    renderMessages();
    markRead();
  } catch {}
}

/* ---------------- membership ---------------- */

function bindMembership() {
  $$("#currency-toggle .seg").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.currency = btn.dataset.currency;
      localStorage.setItem("elira.currency", state.currency);
      $$("#currency-toggle .seg").forEach((b) => b.classList.toggle("active", b === btn));
      renderTiers();
    });
  });
  $("#restore-btn").addEventListener("click", restorePurchases);
}

async function loadSubscription() {
  try {
    state.subscription = await api("/payments/subscription");
  } catch {
    state.subscription = null;
  }
  renderMembershipStatus();
  renderTiers();
}

function renderMembershipStatus() {
  const box = $("#membership-status");
  if (!state.subscription) {
    box.hidden = true;
    box.innerHTML = "";
    return;
  }
  const sub = state.subscription.subscription;
  if (!sub) { box.hidden = true; return; }
  box.hidden = false;
  box.innerHTML = `
    <div><strong>${esc(sub.tier.toUpperCase())} member</strong><br/>
      <span class="small">${sub.cancel_at_period_end ? "Ends" : "Renews"} ${new Date(sub.current_period_end).toLocaleDateString()} · ${money(sub.price_minor, sub.currency)}</span>
    </div>
    <div style="display:flex;gap:8px;flex-wrap:wrap">
      ${sub.cancel_at_period_end ? "" : '<button class="btn btn-quiet" id="cancel-sub">Cancel plan</button>'}
      <button class="btn btn-quiet" id="refresh-sub">Refresh</button>
    </div>`;
  const refresh = $("#refresh-sub");
  if (refresh) refresh.onclick = loadSubscription;
  const cancel = $("#cancel-sub");
  if (cancel) {
    cancel.onclick = async () => {
      if (!confirm("Cancel at the end of the current period? Benefits stay until then.")) return;
      try {
        await api("/payments/cancel", { method: "POST" });
        toast("Cancellation scheduled for the end of the period.");
        loadSubscription();
      } catch (err) { toast(err.message); }
    };
  }
}

const TIERS = [
  {
    code: "essential", name: "Essential", usd: "Free", ngn: "Free",
    tagline: "A considered start",
    features: ["Seven curated introductions daily", "Standard filters", "Verified-member safety", "Messaging with mutual matches"],
  },
  {
    code: "curated", name: "Curated", usd: "$29 / month", ngn: "₦25,000 / month",
    tagline: "More room to choose",
    features: ["Unlimited notes", "Advanced resonance filters", "Quiet read receipts", "Priority verification review"],
  },
  {
    code: "preferred", name: "Preferred", usd: "$59 / month", ngn: "₦50,000 / month",
    tagline: "The full ELIRA experience",
    features: ["Everything in Curated", "Dedicated concierge", "Lagos & Paris private salons", "Editorial profile boost"],
  },
];

function renderTiers() {
  const activeTier = state.subscription && state.subscription.subscription ? state.subscription.subscription.tier : null;
  $("#tiers").innerHTML = TIERS.map((tier) => `
    <div class="tier ${tier.code === "curated" ? "highlight" : ""}">
      <h3>${tier.name}</h3>
      <p class="tagline">${tier.tagline}</p>
      <p class="price">${state.currency === "USD" ? tier.usd : tier.ngn}</p>
      <ul>${tier.features.map((f) => `<li>${esc(f)}</li>`).join("")}</ul>
      ${tier.code === "essential"
        ? `<button class="btn btn-quiet" disabled>${activeTier ? "Included" : "Current plan"}</button>`
        : `<button class="btn ${tier.code === "curated" ? "btn-primary" : "btn-quiet"}" data-checkout="${tier.code}">${activeTier === tier.code ? "Current plan" : "Choose " + tier.name}</button>`}
    </div>`).join("");

  $$("[data-checkout]").forEach((btn) => {
    btn.addEventListener("click", () => checkout(btn.dataset.checkout));
  });
}

async function checkout(tier) {
  try {
    const result = await api("/payments/checkout", {
      method: "POST",
      body: { tier, currency: state.currency, idempotency_key: crypto.randomUUID() },
    });
    toast(`Secure checkout opened · ref ${result.reference}`);
    if (result.authorization_url) window.open(result.authorization_url, "_blank", "noopener");
    setTimeout(loadSubscription, 4000);
  } catch (err) {
    toast(err.message);
  }
}

async function restorePurchases() {
  const receipt = prompt("Paste the App Store / Google Play receipt, or a sandbox receipt for testing:");
  if (!receipt) return;
  try {
    await api("/payments/restore", { method: "POST", body: { provider: "mock", receipt: receipt.trim() } });
    toast("Membership restored.");
    loadSubscription();
  } catch (err) {
    toast(err.message);
  }
}

function money(minor, currency) {
  if (currency === "NGN") return "₦" + Math.round(minor / 100).toLocaleString();
  return "$" + (minor / 100).toFixed(2);
}

/* ---------------- safety ---------------- */

function bindSafety() {
  $("#report-target").addEventListener("change", toggleEvidenceRow);
  $("#report-form").addEventListener("submit", submitReport);
  $("#block-only").addEventListener("click", async () => {
    const target = $("#report-target").value;
    if (!target) return;
    try {
      await api("/safety/block", { method: "POST", body: { user_id: target } });
      toast("Member blocked. They are removed from your discovery and conversations.");
      await Promise.all([loadSafeData(), loadConnections(), loadDiscovery()]);
    } catch (err) { toast(err.message); }
  });
}

async function loadSafeData() {
  try {
    const data = await api("/safety/blocked");
    state.blocked = data.data || [];
  } catch {
    state.blocked = [];
  }
  renderBlocked();
  populateReportTargets();
}

function renderBlocked() {
  const box = $("#blocked-list");
  if (!state.blocked.length) {
    box.innerHTML = '<p class="fineprint">You have not blocked anyone.</p>';
    return;
  }
  box.innerHTML = state.blocked.map((b) => `
    <div class="blocked-row">
      <span>${esc(b.display_name || "Member")}</span>
      <button class="btn btn-quiet" data-unblock="${esc(b.user_id)}">Unblock</button>
    </div>`).join("");
  $$("#blocked-list [data-unblock]").forEach((btn) => {
    btn.addEventListener("click", async () => {
      try {
        await api(`/safety/block/${btn.dataset.unblock}`, { method: "DELETE" });
        toast("Unblocked.");
        loadSafeData();
      } catch (err) { toast(err.message); }
    });
  });
}

function populateReportTargets() {
  const select = $("#report-target");
  const seen = new Map();
  state.conversations.forEach((c) => seen.set(c.other_user_id, { name: c.display_name, conv: c.id }));
  state.matches.forEach((m) => {
    if (!seen.has(m.other_user_id)) seen.set(m.other_user_id, { name: m.display_name, conv: m.conversation_id });
  });
  if (state.activeConv) seen.set(state.activeConv.otherUserId, { name: state.activeConv.name, conv: state.activeConv.id });
  const current = select.value;
  select.innerHTML = '<option value="">Select a member</option>' + Array.from(seen.entries())
    .map(([id, info]) => `<option value="${esc(id)}" data-conv="${esc(info.conv || "")}">${esc(info.name)}</option>`)
    .join("");
  if (current) select.value = current;
  toggleEvidenceRow();
}

function preselectReportTarget(userId) {
  populateReportTargets();
  const select = $("#report-target");
  select.value = userId;
  toggleEvidenceRow();
}

function toggleEvidenceRow() {
  const select = $("#report-target");
  const option = select.options[select.selectedIndex];
  const conv = option ? option.dataset.conv : "";
  state.reportConv = conv || null;
  $("#evidence-row").hidden = !conv;
}

async function submitReport(event) {
  event.preventDefault();
  const target = $("#report-target").value;
  if (!target) { toast("Select a member to report."); return; }
  const option = $("#report-target").selectedOptions[0];
  const conv = option ? option.dataset.conv : "";
  try {
    const data = await api("/safety/report", {
      method: "POST",
      body: {
        reported_id: target,
        reason: $("#report-reason").value,
        notes: $("#report-notes").value,
        include_evidence: Boolean(conv) && $("#report-evidence").checked,
        conversation_id: conv || undefined,
      },
    });
    const report = data.report;
    toast(`Report received. ${report.severity} severity · review due ${new Date(report.sla_deadline).toLocaleString()}`, 6000);
    $("#report-notes").value = "";
    await Promise.all([loadSafeData(), loadConnections(), loadDiscovery()]);
    if (state.activeConv) closeChat();
  } catch (err) {
    toast(err.message);
  }
}

/* ---------------- settings ---------------- */

function bindSettings() {
  $("#profile-form").addEventListener("submit", saveProfile);
  $("#verify-btn").addEventListener("click", submitVerification);
  $("#ghost-toggle").addEventListener("change", async (event) => {
    try {
      state.profile = await api("/profile/settings", {
        method: "PATCH",
        body: { ghost_mode: event.target.checked },
      });
      toast(event.target.checked ? "Ghost mode on. Presence hidden." : "Ghost mode off.");
    } catch (err) { toast(err.message); }
  });
  $("#precision-select").addEventListener("change", async (event) => {
    try {
      state.profile = await api("/profile/settings", {
        method: "PATCH",
        body: { location_precision: event.target.value },
      });
      toast("Location precision updated.");
    } catch (err) { toast(err.message); }
  });
  $("#p-photo-file").addEventListener("change", async (event) => {
    const file = event.target.files && event.target.files[0];
    if (!file) return;
    try {
      const url = await uploadMedia(file);
      $("#p-photo").value = url;
      toast("Photo uploaded. Save your profile to publish it.");
    } catch (err) {
      toast(err.message);
    }
  });
  $("#export-btn").addEventListener("click", async () => {
    try {
      await api("/account/export", { method: "POST" });
      toast("Export queued. Your archive will be ready within 48 hours.");
    } catch (err) { toast(err.message); }
  });
  $("#pause-btn").addEventListener("click", async () => {
    try {
      if (state.paused) {
        await api("/account/resume", { method: "POST" });
        state.paused = false;
        toast("Profile visible again.");
      } else {
        await api("/account/pause", { method: "POST" });
        state.paused = true;
        toast("Profile paused. Your data is untouched.");
      }
    } catch (err) { toast(err.message); }
  });
  $("#delete-btn").addEventListener("click", async () => {
    const password = prompt("Confirm your password to schedule account deletion. You have a 30-day cooling-off period.");
    if (!password) return;
    try {
      await api("/account", { method: "DELETE", body: { password } });
      toast("Account hidden. Permanent deletion occurs after 30 days.", 6000);
      clearSession();
      showAuth();
    } catch (err) { toast(err.message); }
  });
}

async function loadSettings() {
  fillProfileForm();
  try {
    const data = await api("/verification/status");
    const sub = data.submission;
    const label = !sub ? "Not verified" : sub.status === "approved" ? "Verified" : sub.status === "pending" ? "Review in progress" : "Needs attention";
    $("#verification-status").textContent = label + (sub && sub.reason ? " — " + sub.reason : "");
  } catch {
    $("#verification-status").textContent = "Not verified";
  }
}

function fillProfileForm() {
  const p = state.profile;
  $("#p-name").value = p ? p.display_name : "";
  $("#p-gender").value = p ? p.gender : "woman";
  $("#p-intent").value = p ? p.intent : "long_term";
  $("#p-city").value = p ? p.city : "Lagos";
  $("#p-lat").value = p && p.lat != null ? p.lat : 6.5244;
  $("#p-lng").value = p && p.lng != null ? p.lng : 3.3792;
  $("#p-bio").value = p ? p.bio : "";
  $("#p-interests").value = p ? (p.interests || []).join(", ") : "";
  $("#p-photo").value = p && p.photo_urls && p.photo_urls.length ? p.photo_urls[0] : "";
  $("#ghost-toggle").checked = p ? Boolean(p.ghost_mode) : false;
  $("#precision-select").value = p ? p.location_precision : "city";
}

async function saveProfile(event) {
  event.preventDefault();
  const lat = Number($("#p-lat").value);
  const lng = Number($("#p-lng").value);
  try {
    state.profile = await api("/profile", {
      method: "PUT",
      body: {
        display_name: $("#p-name").value.trim(),
        gender: $("#p-gender").value,
        intent: $("#p-intent").value,
        bio: $("#p-bio").value.trim(),
        city: $("#p-city").value.trim(),
        lat: Number.isFinite(lat) ? lat : null,
        lng: Number.isFinite(lng) ? lng : null,
        interests: $("#p-interests").value.split(",").map((s) => s.trim()).filter(Boolean),
        photo_urls: $("#p-photo").value.trim() ? [$("#p-photo").value.trim()] : [],
        location_precision: $("#precision-select").value,
      },
    });
    $("#profile-banner").hidden = true;
    toast("Profile saved.");
    loadDiscovery();
    loadConnections();
  } catch (err) {
    toast(err.message);
  }
}

async function submitVerification() {
  const userId = state.user ? state.user.id : "member";
  try {
    await api("/verification/submit", {
      method: "POST",
      body: { selfie_key: `private/liveness/${userId}`, id_doc_key: `private/government-id/${userId}` },
    });
    $("#verification-status").textContent = "Review in progress";
    toast("Verification submitted. Most reviews complete within four hours.");
  } catch (err) {
    toast(err.message);
  }
}

/* ---------------- boot ---------------- */

document.addEventListener("DOMContentLoaded", () => {
  bindAuth();
  bindNav();
  bindModals();
  bindDiscover();
  bindConnections();
  bindChat();
  bindMembership();
  bindSafety();
  bindSettings();
  if (state.profile) $("#profile-banner").hidden = true;
  if (state.access) {
    loadApp();
  } else {
    showAuth();
  }
  window.addEventListener("online", () => { flushOutbox(); if (state.activeConv) syncActive(); });
  window.addEventListener("focus", () => { if (state.activeConv) flushOutbox(); });
});

async function uploadMedia(file) {
  const form = new FormData();
  form.append("file", file);
  const send = () => fetch(API + "/media", {
    method: "POST",
    headers: { Authorization: "Bearer " + state.access, "X-Device-ID": state.deviceId },
    body: form,
  });
  let res = await send();
  if (res.status === 401 && (await refreshTokens())) {
    res = await send();
  }
  let data = null;
  try { data = await res.json(); } catch {}
  if (!res.ok) {
    throw new Error(data && data.error ? data.error.message : "Upload failed. Use a JPEG or PNG under 8MB.");
  }
  return data.url;
}
