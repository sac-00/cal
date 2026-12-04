"use strict";

// Charge les métriques depuis le backend Go (/metrics) si disponible,
// sinon depuis le JSON statique (déploiement GitHub Pages).
async function loadMetrics() {
  const candidates = ["/metrics", "./data/metrics.json", "data/metrics.json"];
  for (const url of candidates) {
    try {
      const res = await fetch(url);
      if (res.ok) return await res.json();
    } catch (e) { /* on essaie la source suivante */ }
  }
  throw new Error("Impossible de charger les métriques");
}

const DAY_MS = 24 * 60 * 60 * 1000;
const WEEKS = 53;

function dayKey(ts) {
  return new Date(ts).toISOString().slice(0, 10);
}

function startOfWeek(d) {
  const date = new Date(d);
  const day = (date.getUTCDay() + 6) % 7; // lundi = 0
  date.setUTCDate(date.getUTCDate() - day);
  date.setUTCHours(0, 0, 0, 0);
  return date;
}

function levelFor(count, max) {
  if (count === 0) return 0;
  const ratio = count / max;
  if (ratio <= 0.25) return 1;
  if (ratio <= 0.5) return 2;
  if (ratio <= 0.75) return 3;
  return 4;
}

function formatDate(key) {
  return new Date(key + "T00:00:00Z").toLocaleDateString("fr-FR", {
    weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "UTC",
  });
}

const state = { metrics: [], topic: null, byDay: new Map(), dayIndex: new Map() };

function buildIndex(metrics, topic) {
  state.byDay = new Map();
  state.dayIndex = new Map();
  for (const m of metrics) {
    if (topic && m.topic !== topic) continue;
    const key = dayKey(m.timestamp);
    if (!state.byDay.has(key)) state.byDay.set(key, []);
    state.byDay.get(key).push(m);
    state.dayIndex.set(key, m.topic === topic || !topic ? m.topic : m.topic);
  }
}

function renderTopics(topics, counts) {
  const nav = document.getElementById("topics");
  nav.innerHTML = "";
  const all = document.createElement("button");
  all.textContent = "Tous";
  const allCount = document.createElement("span");
  allCount.className = "count";
  allCount.textContent = counts.all;
  all.appendChild(allCount);
  if (!state.topic) all.classList.add("active");
  all.onclick = () => selectTopic(null);
  nav.appendChild(all);
  for (const t of topics) {
    const btn = document.createElement("button");
    btn.textContent = t;
    const c = document.createElement("span");
    c.className = "count";
    c.textContent = counts[t] || 0;
    btn.appendChild(c);
    if (state.topic === t) btn.classList.add("active");
    btn.onclick = () => selectTopic(t);
    nav.appendChild(btn);
  }
}

function selectTopic(topic) {
  state.topic = topic;
  buildIndex(state.metrics, topic);
  renderTopics([...new Set(state.metrics.map((m) => m.topic))], topicCounts());
  renderCalendar();
  document.getElementById("day-detail").hidden = true;
}

function topicCounts() {
  const counts = { all: state.metrics.length };
  for (const m of state.metrics) counts[m.topic] = (counts[m.topic] || 0) + 1;
  return counts;
}

function renderCalendar() {
  const cal = document.getElementById("calendar");
  cal.innerHTML = "";
  const title = document.getElementById("calendar-title");
  const total = document.getElementById("calendar-total");
  title.textContent = state.topic ? `Topic : ${state.topic}` : "Tous les topics";

  let shown = 0;
  for (const list of state.byDay.values()) shown += list.length;
  total.textContent = `${shown} événement${shown > 1 ? "s" : ""} sur les ${WEEKS} dernières semaines`;

  const today = new Date();
  today.setUTCHours(0, 0, 0, 0);
  const end = startOfWeek(today).getTime() + 6 * DAY_MS;
  const firstMonday = startOfWeek(today).getTime() - (WEEKS - 1) * 7 * DAY_MS;

  const max = Math.max(1, ...[...state.byDay.values()].map((l) => l.length));

  const tooltip = document.getElementById("tooltip");
  for (let w = 0; w < WEEKS; w++) {
    for (let dow = 0; dow < 7; dow++) {
      const t = firstMonday + w * 7 * DAY_MS + dow * DAY_MS;
      const cell = document.createElement("div");
      cell.className = "cell";
      if (t <= end) {
        const key = new Date(t).toISOString().slice(0, 10);
        const events = state.byDay.get(key) || [];
        cell.classList.add(`lvl${levelFor(events.length, max)}`);
        cell.dataset.date = key;
        cell.dataset.count = events.length;
        cell.addEventListener("mousemove", (e) => {
          tooltip.hidden = false;
          tooltip.textContent = `${events.length} événement${events.length > 1 ? "s" : ""} le ${formatDate(key)}`;
          tooltip.style.left = e.clientX + 12 + "px";
          tooltip.style.top = e.clientY + 12 + "px";
        });
        cell.addEventListener("mouseleave", () => { tooltip.hidden = true; });
        cell.addEventListener("click", () => showDay(key));
      } else {
        cell.style.visibility = "hidden";
      }
      cal.appendChild(cell);
    }
  }
}

function showDay(key) {
  const section = document.getElementById("day-detail");
  const title = document.getElementById("day-title");
  const list = document.getElementById("day-events");
  const events = (state.byDay.get(key) || []).slice().sort((a, b) => a.timestamp.localeCompare(b.timestamp));
  title.textContent = formatDate(key);
  list.innerHTML = "";
  if (events.length === 0) {
    const li = document.createElement("li");
    li.textContent = "Aucun événement";
    list.appendChild(li);
  }
  for (const m of events) {
    const li = document.createElement("li");
    const time = document.createElement("span");
    time.className = "time";
    time.textContent = new Date(m.timestamp).toLocaleTimeString("fr-FR", { hour: "2-digit", minute: "2-digit", timeZone: "UTC" }) + " UTC";
    const tag = document.createElement("span");
    tag.className = "topic-tag";
    tag.textContent = m.topic;
    li.appendChild(time);
    li.appendChild(tag);
    li.appendChild(document.createTextNode(m.content || "(sans contenu)"));
    list.appendChild(li);
  }
  section.hidden = false;
  section.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

(async function init() {
  try {
    state.metrics = await loadMetrics();
  } catch (e) {
    document.getElementById("calendar-title").textContent = "Erreur de chargement des données";
    return;
  }
  const allTopics = [...new Set(state.metrics.map((m) => m.topic))].sort();
  buildIndex(state.metrics, null);
  renderTopics(allTopics, topicCounts());
  renderCalendar();
})();
