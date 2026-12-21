// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

"use strict";

const $ = (id) => document.getElementById(id);
const pageSize = 25;
let agents = [];
let page = 0;
let refreshing = null;
let selected = null;
let previousFocus = null;
let lastSnapshot = null;

// Agent text is always inserted as text, including model output and event data.
function element(tag, className = "", text = "") {
  const result = document.createElement(tag);
  result.className = className;
  result.textContent = text;
  return result;
}

function stateGroup(state) {
  const groups = {
    starting: "running",
    planning: "running",
    pausing: "running",
    awaiting_feedback: "waiting",
    awaiting_input: "waiting",
    succeeded: "completed",
    satisfied: "completed",
    unmet: "failed",
  };
  return groups[state] || state || "unknown";
}

function badge(state, label) {
  const labels = {
    online: "Reachable",
    unavailable: "Unavailable",
    waiting: "Waiting for input",
  };
  const group = stateGroup(state);
  // Class names come from our own set, never from task or model text.
  const known = [
    "online",
    "unavailable",
    "waiting",
    "running",
    "completed",
    "failed",
    "paused",
    "stopped",
    "interrupted",
  ];
  const result = element(
    "span",
    "badge" + (known.includes(group) ? " " + group : ""),
  );
  result.textContent =
    label || labels[group] || (state ? state.replaceAll("_", " ") : "Unknown");
  return result;
}

function taskRows() {
  return agents.flatMap((agent) =>
    agent.tasks.map((task) => ({ agent, task })),
  );
}

async function api(path, options = {}) {
  const response = await fetch(path, {
    credentials: "same-origin",
    cache: "no-store",
    ...options,
    headers: { ...taskControls.authHeaders(), ...options.headers },
  });
  if (!response.ok) {
    if (response.status === 401)
      throw Object.assign(
        new Error(
          "Open the complete link printed by nemocua portal to connect this browser.",
        ),
        { status: response.status },
      );
    throw Object.assign(
      new Error((await response.text()).trim() || "Cannot read agent data."),
      { status: response.status },
    );
  }
  return response.status === 204 ? null : response.json();
}

function showError(id, message) {
  $(id).textContent = message;
  $(id).hidden = !message;
}

function vmName(agent) {
  return agent.vm_name || agent.vm || "No linked VM";
}

function restoreFocus(reference) {
  const target = reference?.isConnected
    ? reference
    : [...document.querySelectorAll("[data-focus-key]")].find(
        (node) =>
          reference?.dataset?.focusKey &&
          node.dataset.focusKey === reference.dataset.focusKey,
      );
  target?.focus({ preventScroll: true });
}

function renderStats() {
  const tasks = taskRows();
  const reachable = agents.filter((agent) => agent.available).length;
  $("nav-count").textContent = agents.length;
  $("agent-count").textContent = agents.length;
  $("stat-agents").textContent = reachable;
  $("stat-total-agents").textContent =
    `${agents.length} registered · ${agents.length - reachable} unavailable`;
  $("stat-running").textContent = tasks.filter(
    ({ task }) => stateGroup(task.state) === "running",
  ).length;
  $("stat-waiting").textContent = tasks.filter(
    ({ task }) => stateGroup(task.state) === "waiting",
  ).length;
  $("stat-tasks").textContent = tasks.length.toLocaleString();
  $("work-count").textContent = tasks.length.toLocaleString();
}

function renderAgents() {
  const cards = agents.map((agent) => {
    const card = element("article", "agent-card");
    const top = element("div", "agent-top");
    const symbol = element("span", "agent-symbol", "▣");
    symbol.setAttribute("aria-hidden", "true");
    const identity = element("div");
    identity.append(
      element("h3", "agent-name", agent.id),
      element(
        "p",
        "agent-meta",
        `${agent.runtime || "Unconfigured"} agent · ${agent.gateway || "No gateway binding"}`,
      ),
    );
    const availability = element("div", "agent-state");
    availability.append(badge(agent.available ? "online" : "unavailable"));
    top.append(symbol, identity, availability);
    const target = element("div", "agent-target", "Target ");
    target.append(element("strong", "", vmName(agent)));
    const bottom = element("div", "agent-bottom");
    const running = agent.tasks.filter(
      (task) => stateGroup(task.state) === "running",
    ).length;
    bottom.append(
      element(
        "span",
        "",
        agent.available
          ? `${agent.tasks.length.toLocaleString()} tasks · ${running} recorded as running`
          : "Task history unavailable",
      ),
    );
    const view = element("button", "button", "View work →");
    view.dataset.focusKey = `agent/${agent.id}`;
    view.type = "button";
    view.addEventListener("click", () => {
      $("agent-filter").value = agent.id;
      page = 0;
      renderTasks();
      $("work").scrollIntoView({ behavior: "smooth" });
      $("search").focus({ preventScroll: true });
    });
    bottom.append(view);
    bottom.append(...taskControls.agentButtons(agent));
    card.append(top, target);
    if (agent.error) card.append(element("p", "agent-error", agent.error));
    card.append(bottom);
    return card;
  });
  if (!cards.length)
    cards.push(
      element(
        "div",
        "empty",
        "No registered agents yet. Create an agent sandbox with nemocua sandbox create, then refresh.",
      ),
    );
  $("agent-grid").replaceChildren(...cards);
  const filter = $("agent-filter");
  const keys = [...filter.options].slice(1).map((option) => option.value);
  if (
    JSON.stringify(keys) !== JSON.stringify(agents.map((agent) => agent.id))
  ) {
    const current = filter.value;
    filter.replaceChildren(
      new Option("All agents", ""),
      ...agents.map((agent) => new Option(agent.id, agent.id)),
    );
    if (agents.some((agent) => agent.id === current)) filter.value = current;
  }
}

function renderTasks() {
  const search = $("search").value.trim().toLowerCase();
  const agentID = $("agent-filter").value;
  const state = $("state-filter").value;
  const rows = taskRows().filter(
    ({ agent, task }) =>
      (!agentID || agent.id === agentID) &&
      (!state || stateGroup(task.state) === state) &&
      (!search ||
        [agent.id, vmName(agent), task.task_id, task.query]
          .join(" ")
          .toLowerCase()
          .includes(search)),
  );
  page = Math.max(0, Math.min(page, Math.ceil(rows.length / pageSize) - 1));
  const start = page * pageSize;
  const rendered = rows
    .slice(start, start + pageSize)
    .map(({ agent, task }) => {
      const row = element("tr");
      const titleCell = element("td");
      const link = element("button", "task-link", task.task_id);
      link.dataset.focusKey = `task/${agent.id}/${task.task_id}`;
      link.type = "button";
      link.addEventListener("click", () => openTask(agent, task));
      titleCell.append(
        link,
        element("p", "task-query", task.query || "No instructions recorded"),
      );
      const agentCell = element("td");
      agentCell.append(
        element("div", "task-agent", agent.id),
        element("div", "task-vm", vmName(agent)),
      );
      const stateCell = element("td");
      stateCell.append(badge(task.state));
      const arrow = element("td", "", "›");
      arrow.setAttribute("aria-hidden", "true");
      row.append(
        titleCell,
        agentCell,
        stateCell,
        element("td", "revision", String(task.revision)),
        arrow,
      );
      return row;
    });
  $("tasks").replaceChildren(...rendered);
  $("task-empty").hidden = rows.length !== 0;
  $("page-info").textContent = rows.length
    ? `${start + 1}–${Math.min(start + pageSize, rows.length)} of ${rows.length.toLocaleString()} tasks`
    : "0 tasks";
  $("previous").disabled = page === 0;
  $("next").disabled = start + pageSize >= rows.length;
}

function refresh(force = false) {
  if (refreshing) return force ? refreshing.then(() => refresh()) : refreshing;
  refreshing = refreshOverview().finally(() => {
    refreshing = null;
  });
  return refreshing;
}

async function refreshOverview() {
  $("refresh").disabled = true;
  try {
    const data = await api("/api/agents");
    taskControls.configure(data.controls_enabled);
    // Check times change on every poll, even when the saved work is unchanged.
    const snapshot = JSON.stringify([
      data.controls_enabled,
      data.agents.map(({ checked_at, ...agent }) => agent),
    ]);
    const focused = document.activeElement;
    agents = data.agents;
    if (snapshot !== lastSnapshot) {
      renderStats();
      renderAgents();
      renderTasks();
      lastSnapshot = snapshot;
      if (!focused.isConnected) restoreFocus(focused);
    }
    showError("error", "");
    $("updated").textContent =
      `Updated ${new Date(data.checked_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" })}`;
  } catch (error) {
    showError(
      "error",
      error.message +
        (agents.length ? " Showing the last successful snapshot." : ""),
    );
    $("updated").textContent = "Refresh failed";
    if (!agents.length) {
      lastSnapshot = null;
      $("agent-grid").replaceChildren(
        element(
          "div",
          "empty",
          "Agent data is unavailable. Check the connection, then refresh.",
        ),
      );
    }
  } finally {
    $("refresh").disabled = false;
  }
}

function detailURL(context) {
  return `/api/agents/${encodeURIComponent(context.agent.id)}/tasks/${encodeURIComponent(context.task.task_id)}`;
}

function section(title) {
  const result = element("section", "detail-section");
  result.append(element("h3", "", title));
  return result;
}

function renderPlan(detail) {
  const result = section("Plan and progress");
  const plan = detail.plan;
  if (!plan?.steps?.length) {
    result.append(element("p", "muted", "No plan recorded yet."));
    return result;
  }
  const states = new Map(
    (detail.steps || []).map((step) => [step.step_id, step.status]),
  );
  plan.steps.forEach((step, index) => {
    const item = element("div", "step");
    const body = element("div", "step-body");
    body.append(
      element("strong", "", step.id),
      element("p", "", step.description || "Reused step"),
    );
    if (step.dependencies?.length)
      body.append(
        element(
          "div",
          "step-dependencies",
          "Depends on: " + step.dependencies.join(", "),
        ),
      );
    item.append(
      element("span", "step-number", String(index + 1)),
      body,
      badge(states.get(step.id) || "pending"),
    );
    result.append(item);
  });
  return result;
}

function renderResult(detail) {
  const result = section("Result");
  if (!detail.final) {
    result.append(element("p", "muted", "No final result has been recorded."));
    return result;
  }
  result.append(
    element(
      "p",
      "result-text",
      detail.final.conclusion || JSON.stringify(detail.final, null, 2),
    ),
  );
  for (const requirement of detail.final.requirements || []) {
    const item = element("div", "requirement");
    item.append(
      badge(requirement.status),
      document.createTextNode(
        requirement.requirement || requirement.requirement_id || "Requirement",
      ),
    );
    if (requirement.reason) item.append(element("p", "", requirement.reason));
    result.append(item);
  }
  return result;
}

function renderDetail(detail, context) {
  const meta = element("div", "detail-meta");
  meta.append(
    badge(detail.status || detail.state),
    element(
      "span",
      "",
      `${detail.mode || "Unknown mode"} · Revision ${detail.revision}`,
    ),
    element("span", "", `${detail.used_requests} model requests`),
  );
  const instructions = section("Instructions");
  instructions.append(element("p", "query-full", detail.query));
  const parts = [meta, taskControls.taskActions(detail, context), instructions];
  const pending = (detail.requests || []).filter(
    (request) =>
      (!request.status || request.status === "pending") &&
      (!request.kind || request.kind === "input"),
  );
  if (pending.length) {
    const requests = section("Waiting for input");
    for (const request of pending) {
      const item = element("div", "pending-request");
      item.append(
        element(
          "p",
          "",
          request.question ||
            request.payload?.question ||
            request.prompt ||
            request.kind ||
            "Pending request",
        ),
      );
      const form = taskControls.requestForm(request, context);
      if (form.children.length) item.append(form);
      else item.append(element("pre", "", JSON.stringify(request, null, 2)));
      requests.append(item);
    }
    parts.push(requests);
  }
  parts.push(renderPlan(detail), renderResult(detail));
  if (detail.missing_artifacts?.length) {
    const missing = section("Missing artifacts");
    missing.append(
      element("p", "query-full", detail.missing_artifacts.join("\n")),
    );
    parts.push(missing);
  }
  const hint = element("div", "cli-hint", "Inspect with the CLI: ");
  hint.append(
    element(
      "code",
      "",
      `nemocua task status ${context.agent.id} --task-id ${context.task.task_id}`,
    ),
  );
  parts.push(hint);
  const focused = document.activeElement;
  const selection =
    focused.tagName === "TEXTAREA"
      ? [focused.selectionStart, focused.selectionEnd]
      : null;
  $("detail-body").replaceChildren(...parts);
  if (!focused.isConnected) {
    restoreFocus(focused);
    if (selection && document.activeElement.tagName === "TEXTAREA")
      document.activeElement.setSelectionRange(...selection);
  }
}

function refreshDetail(force = false) {
  const context = selected;
  if (!context) return Promise.resolve();
  if (context.work)
    return force
      ? context.work.then(() =>
          selected === context ? refreshDetail() : undefined,
        )
      : context.work;
  context.work = loadDetail(context).finally(() => {
    context.work = null;
  });
  return context.work;
}

async function loadDetail(context) {
  try {
    const detail = await api(detailURL(context), {
      signal: context.abort.signal,
    });
    if (selected !== context) return;
    const serialized = JSON.stringify(detail);
    if (serialized !== context.last) {
      renderDetail(detail, context);
      context.last = serialized;
    }
    showError("detail-error", "");
    $("detail-status").textContent =
      `Saved task state · Updated ${new Date().toLocaleTimeString()}`;
  } catch (error) {
    if (selected === context && error.name !== "AbortError") {
      showError("detail-error", error.message);
      $("detail-status").textContent =
        "Task refresh failed. Previously loaded details may be stale.";
    }
  }
}

function eventNodes(events) {
  return events
    .slice()
    .reverse()
    .map((event) => {
      const item = element("details", "event");
      const title = event.data?.event || event.kind || "Event";
      const summary = element("summary", "", `#${event.seq} · ${title}`);
      const timestamp = event.data?.timestamp || event.data?.created_at;
      if (timestamp) summary.append(element("time", "", timestamp));
      item.append(
        summary,
        element("pre", "", JSON.stringify(event.data, null, 2)),
      );
      return item;
    });
}

async function refreshEvents() {
  const context = selected;
  if (!context || context.eventsBusy || !$("events-panel")?.open) return;
  context.eventsBusy = true;
  $("refresh-events").disabled = true;
  try {
    const data = await api(
      detailURL(context) + "/events?after=" + context.cursor,
      { signal: context.abort.signal },
    );
    if (selected !== context) return;
    const known = new Set(context.events.map((event) => event.seq));
    context.events = [
      ...context.events,
      ...data.events.filter((event) => !known.has(event.seq)),
    ].slice(-300);
    context.cursor = data.next;
    // Leave expanded event records intact when no new data arrived.
    if (data.events.length || !context.eventsLoaded)
      $("events-list").replaceChildren(...eventNodes(context.events));
    context.eventsLoaded = true;
    $("events-info").textContent = context.events.length
      ? `${context.events.length} loaded events · newest first`
      : "No events recorded yet.";
    $("refresh-events").textContent = data.more
      ? "Load newer events"
      : "Refresh events";
    $("events-error").hidden = true;
  } catch (error) {
    if (selected === context && error.name !== "AbortError")
      showError("events-error", error.message);
  } finally {
    context.eventsBusy = false;
    if (selected === context) $("refresh-events").disabled = false;
  }
}

function openTask(agent, task) {
  selected?.abort.abort();
  previousFocus = document.activeElement;
  const context = {
    agent,
    task,
    abort: new AbortController(),
    cursor: 0,
    events: [],
  };
  selected = context;
  $("task-agent").textContent = agent.id + " / " + vmName(agent);
  $("task-title").textContent = task.task_id;
  $("detail-status").textContent = "Loading task…";
  showError("detail-error", "");
  const body = element("div");
  body.id = "detail-body";
  const events = element("details", "detail-section");
  events.id = "events-panel";
  events.append(element("summary", "", "Events"));
  const controls = element("div", "event-meta");
  const info = element("p", "", "Loading the latest 100 events…");
  info.id = "events-info";
  const refresh = element("button", "button compact", "Refresh events");
  refresh.id = "refresh-events";
  refresh.type = "button";
  refresh.addEventListener("click", refreshEvents);
  controls.append(info, refresh);
  const error = element("div", "notice error");
  error.id = "events-error";
  error.setAttribute("role", "alert");
  error.hidden = true;
  const list = element("div");
  list.id = "events-list";
  events.append(controls, error, list);
  events.addEventListener("toggle", () => {
    if (events.open && !context.eventsLoaded) refreshEvents();
  });
  $("task-detail").replaceChildren(body, events);
  $("task-dialog").showModal();
  refreshDetail();
}

$("close-task").addEventListener("click", () => $("task-dialog").close());
$("task-dialog").addEventListener("close", () => {
  selected?.abort.abort();
  selected = null;
  restoreFocus(previousFocus);
});
$("refresh").addEventListener("click", () => {
  refresh();
  refreshDetail();
  refreshEvents();
});
for (const id of ["search", "agent-filter", "state-filter"]) {
  $(id).addEventListener(id === "search" ? "input" : "change", () => {
    page = 0;
    renderTasks();
  });
}
$("previous").addEventListener("click", () => {
  page--;
  renderTasks();
});
$("next").addEventListener("click", () => {
  page++;
  renderTasks();
});

async function start() {
  try {
    const token = new URLSearchParams(location.hash.slice(1)).get("token");
    if (token) {
      history.replaceState(null, "", location.pathname);
      const session = await api("/api/session", {
        method: "POST",
        headers: { Authorization: "Bearer " + token },
      });
      taskControls.authorize(session.action_token);
    }
    await refresh();
    taskControls.recover();
    setInterval(() => {
      if (!document.hidden) {
        refresh();
        refreshDetail();
        refreshEvents();
      }
    }, 15000);
  } catch (error) {
    showError("error", error.message);
    $("updated").textContent = "Connection required";
  }
}

start();
