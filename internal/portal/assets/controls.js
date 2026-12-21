// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

"use strict";

const taskControls = (() => {
  const $ = (id) => document.getElementById(id);
  let enabled = false;
  let actionToken = "";
  try {
    actionToken = sessionStorage.getItem("nemocua-portal-action-token") || "";
  } catch {
    /* Storage may be disabled. */
  }
  const busy = new Map();
  const drafts = new Map();
  let dialogSubmit = null;
  let dialogFocus = null;
  let dialogVersion = 0;

  function configure(value) {
    enabled = Boolean(value && actionToken);
    $("portal-mode").textContent = enabled ? "OPERATOR CONTROLS" : "READ ONLY";
    $("portal-description").textContent = enabled
      ? "Monitor work and control agent tasks"
      : "Read-only monitoring";
  }

  function actionButton(label, agentID, onClick, className = "") {
    const button = element("button", "button " + className, label);
    button.type = "button";
    button.dataset.controlAgent = agentID;
    button.disabled = busy.has(agentID) || !actionToken;
    if (!actionToken)
      button.title =
        "Open the complete printed portal link to enable task controls.";
    button.addEventListener("click", onClick);
    return button;
  }

  function updateBusy() {
    for (const button of document.querySelectorAll("[data-control-agent]")) {
      button.disabled =
        busy.has(button.dataset.controlAgent) ||
        !actionToken ||
        button.dataset.unavailable === "true";
    }
  }

  function notification(operation) {
    let notice = document.getElementById("operation-" + operation.id);
    if (!notice) {
      notice = element("div", "notice operation");
      notice.id = "operation-" + operation.id;
      $("operations").prepend(notice);
      while ($("operations").children.length > 5)
        $("operations").lastElementChild.remove();
    }
    notice.className =
      "notice operation " +
      (operation.state === "failed" ||
      operation.state === "unknown" ||
      operation.warning
        ? "error"
        : "");
    const text = `${operation.agent_id} / ${operation.task_id}: ${operation.message || operation.action + " in progress…"}`;
    notice.replaceChildren(element("span", "", text));
    if (operation.warning) notice.append(element("p", "", operation.warning));
    if (operation.state !== "running") {
      const close = element("button", "button compact", "Dismiss");
      close.type = "button";
      close.addEventListener("click", () => notice.remove());
      notice.append(close);
    }
  }

  function remember() {
    try {
      sessionStorage.setItem(
        "nemocua-portal-operations",
        JSON.stringify([...busy.values()]),
      );
    } catch {
      /* Storage may be disabled. */
    }
  }

  async function waitOperation(operation) {
    notification(operation);
    while (operation.state === "running") {
      await new Promise((resolve) => setTimeout(resolve, 500));
      try {
        operation = await api(
          "/api/operations/" + encodeURIComponent(operation.id),
        );
        notification(operation);
      } catch (error) {
        if (error.status === 404) {
          operation = {
            ...operation,
            state: "unknown",
            message:
              "Action outcome is unknown because its operation record is unavailable. Refresh task state before sending another action.",
          };
          notification(operation);
          return operation;
        }
        notification({
          ...operation,
          message:
            "Action status is unknown. Retrying status checks; do not send the action again.",
          warning: error.message,
        });
        await new Promise((resolve) => setTimeout(resolve, 2000));
      }
    }
    return operation;
  }

  async function perform(agent, action) {
    if (busy.has(agent.id))
      throw new Error("An action is already in progress for this agent.");
    const id = crypto.randomUUID();
    const pending = {
      id,
      agent_id: agent.id,
      task_id: action.task_id,
      action: action.action,
      state: "running",
    };
    busy.set(agent.id, pending);
    remember();
    updateBusy();
    let finished = false;
    try {
      let accepted;
      try {
        accepted = await api(
          `/api/agents/${encodeURIComponent(agent.id)}/actions`,
          {
            method: "POST",
            headers: {
              "Content-Type": "application/json",
              "X-NemoCUA-Action": actionToken,
              "Idempotency-Key": id,
            },
            body: JSON.stringify(action),
          },
        );
      } catch (error) {
        if (error.status >= 400 && error.status < 500 && error.status !== 408) {
          finished = true;
          throw error;
        }
        // The server may have accepted the action. Poll its ID without replaying it.
        accepted = pending;
      }
      const completed = await waitOperation(accepted);
      finished = true;
      if (completed.state !== "succeeded") {
        throw Object.assign(new Error(completed.message), {
          operationState: completed.state,
        });
      }
      return completed;
    } catch (error) {
      notification({
        ...pending,
        state: error.operationState || "failed",
        message:
          error.message + " Refresh task state before sending another action.",
      });
      throw error;
    } finally {
      if (finished) {
        busy.delete(agent.id);
        remember();
      }
      updateBusy();
      // A task-data refresh must not hold a completed operation open.
      refreshDetail(true);
      refresh(true);
    }
  }

  async function recover() {
    let saved;
    try {
      saved = JSON.parse(
        sessionStorage.getItem("nemocua-portal-operations") || "[]",
      );
    } catch {
      return;
    }
    if (!Array.isArray(saved)) return;
    for (const operation of saved) {
      if (
        !operation ||
        typeof operation.id !== "string" ||
        typeof operation.agent_id !== "string"
      )
        continue;
      busy.set(operation.agent_id, operation);
      waitOperation(operation).then(() => {
        busy.delete(operation.agent_id);
        remember();
        updateBusy();
        refresh();
        refreshDetail();
      });
    }
    updateBusy();
  }

  function field(label, name, value = "", multiline = false) {
    const container = element("label", "control-field", label);
    const input = element(multiline ? "textarea" : "input");
    input.name = name;
    input.value = value;
    input.required = true;
    input.maxLength = multiline ? 32000 : 128;
    if (multiline) input.rows = 5;
    container.append(input);
    return { container, input };
  }

  function checkbox(label, checked) {
    const container = element("label", "control-check");
    const input = element("input");
    input.type = "checkbox";
    input.checked = checked;
    container.append(input, document.createTextNode(label));
    return { container, input };
  }

  function openDialog(title, description, body, submitText, submit) {
    dialogVersion++;
    dialogFocus = document.activeElement;
    $("action-title").textContent = title;
    $("action-description").textContent = description;
    $("action-fields").replaceChildren(...body);
    $("action-submit").textContent = submitText;
    $("action-submit").disabled = false;
    showError("action-error", "");
    dialogSubmit = submit;
    $("action-dialog").showModal();
  }

  function newTask(agent) {
    const id = field(
      "Task ID",
      "task_id",
      "task-" + new Date().toISOString().replace(/\D/g, "").slice(0, 14),
    );
    id.input.pattern = "[A-Za-z0-9][A-Za-z0-9._\\-]{0,127}";
    const instructions = field("Instructions", "query", "", true);
    const approval = checkbox(
      "Approve all future tool calls for this task",
      false,
    );
    const fields = [id.container, instructions.container];
    if (agent.runtime === "native") fields.push(approval.container);
    else
      fields.push(
        element(
          "p",
          "muted",
          "Codex runs with its existing automatic tool approval policy.",
        ),
      );
    openDialog(
      "Start task",
      `${agent.id} / ${vmName(agent)}`,
      fields,
      "Start task",
      async () => {
        const taskID = id.input.value.trim();
        await perform(agent, {
          action: "start",
          task_id: taskID,
          query: instructions.input.value,
          ...(approval.input.checked ? { approve_tools: true } : {}),
        });
        return () => openTask(agent, { task_id: taskID });
      },
    );
  }

  function agentButtons(agent) {
    if (!enabled) return [];
    const button = actionButton(
      "Start task",
      agent.id,
      () => newTask(agent),
      "primary compact",
    );
    button.dataset.focusKey = `start/${agent.id}`;
    if (!agent.available || !agent.vm) {
      button.dataset.unavailable = "true";
      button.disabled = true;
      button.title = agent.vm
        ? "Agent data is unavailable."
        : "Link a target VM with the CLI before starting a task.";
    }
    return [button];
  }

  function taskActions(detail, context) {
    const result = element("div", "task-actions");
    if (!enabled) return result;
    const state = detail.status || detail.state;
    if (["completed", "succeeded", "failed", "stopped"].includes(state))
      return result;
    const run = (kind) =>
      perform(context.agent, { action: kind, task_id: detail.task_id }).catch(
        (error) => showError("detail-error", error.message),
      );
    if (
      [
        "running",
        "starting",
        "planning",
        "awaiting_input",
        "awaiting_feedback",
      ].includes(state)
    )
      result.append(
        actionButton("Pause task", context.agent.id, () => run("pause")),
      );
    if (
      ["paused", "interrupted", "awaiting_input", "awaiting_feedback"].includes(
        state,
      )
    ) {
      const resume = actionButton(
        "Resume task",
        context.agent.id,
        () => run("resume"),
        "primary",
      );
      if (
        (detail.requests || []).some(
          (request) => request.kind === "input" && request.status === "pending",
        )
      ) {
        resume.dataset.unavailable = "true";
        resume.disabled = true;
        resume.title = "Answer pending requests first.";
      }
      result.append(resume);
    }
    if (
      ["running", "paused", "awaiting_input", "awaiting_feedback"].includes(
        state,
      )
    ) {
      result.append(
        actionButton("Send correction", context.agent.id, () => {
          const message = field("Correction", "message", "", true);
          openDialog(
            "Send correction",
            `${context.agent.id} / ${detail.task_id}`,
            [message.container],
            "Send correction",
            async () => {
              await perform(context.agent, {
                action: "inject",
                task_id: detail.task_id,
                message: message.input.value,
              });
            },
          );
        }),
      );
    }
    result.append(
      actionButton(
        "Stop task",
        context.agent.id,
        () => {
          openDialog(
            "Stop task?",
            `${context.agent.id} / ${detail.task_id}`,
            [
              element(
                "p",
                "",
                "This task cannot be resumed after it stops. Its saved work is retained.",
              ),
            ],
            "Stop task",
            async () => {
              await perform(context.agent, {
                action: "stop",
                task_id: detail.task_id,
                confirmed: true,
              });
            },
          );
        },
        "danger",
      ),
    );
    return result;
  }

  function requestForm(request, context) {
    const form = element("form", "response-form");
    const requestID = request.id || request.request_id;
    if (!enabled || request.kind !== "input" || !requestID) return form;
    const key = `${context.agent.id}/${context.task.task_id}/${requestID}`;
    const draft = drafts.get(key) || { message: "", continue: true };
    const approvals = request.payload?.approvals || [];
    const follow = checkbox(
      "Continue when all pending requests have an answer",
      draft.continue,
    );
    follow.input.addEventListener("change", () => {
      draft.continue = follow.input.checked;
      drafts.set(key, draft);
    });
    const submit = async (decision) => {
      try {
        await perform(context.agent, {
          action: "respond",
          task_id: context.task.task_id,
          request_id: requestID,
          continue: follow.input.checked,
          ...(decision ? { decision } : { message: draft.message }),
        });
        drafts.delete(key);
      } catch (error) {
        showError("detail-error", error.message);
      }
    };
    if (approvals.length) {
      for (const call of approvals) {
        const item = element("div", "approval-call");
        item.append(
          element("strong", "", call.tool || "Tool"),
          element(
            "p",
            "muted",
            [call.call_id, call.step_id, call.profile]
              .filter(Boolean)
              .join(" · "),
          ),
          element(
            "pre",
            "",
            call.args_display ?? JSON.stringify(call.args, null, 2),
          ),
        );
        form.append(item);
      }
      const approve = actionButton(
        "Approve tool use",
        context.agent.id,
        () => submit("approve"),
        "primary",
      );
      if (request.host_verified === false) {
        approve.disabled = true;
        approve.dataset.unavailable = "true";
        form.append(
          element(
            "p",
            "notice error",
            "This MCP request could not be verified by the host broker. Refresh before approving.",
          ),
        );
      }
      form.append(
        follow.container,
        approve,
        actionButton(
          "Deny tool use",
          context.agent.id,
          () => submit("deny"),
          "danger",
        ),
      );
    } else {
      const answer = field("Your answer", "message", draft.message, true);
      answer.input.dataset.focusKey = `reply/${key}`;
      answer.input.addEventListener("input", () => {
        draft.message = answer.input.value;
        drafts.set(key, draft);
      });
      const send = actionButton(
        "Send response",
        context.agent.id,
        () => {},
        "primary",
      );
      send.type = "submit";
      form.append(answer.container, follow.container, send);
      form.addEventListener("submit", (event) => {
        event.preventDefault();
        submit();
      });
    }
    return form;
  }

  $("action-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    if ($("action-submit").disabled) return;
    $("action-submit").disabled = true;
    const version = dialogVersion;
    try {
      const after = await dialogSubmit();
      if (version === dialogVersion && $("action-dialog").open) {
        $("action-dialog").close();
        if (typeof after === "function") after();
      }
    } catch (error) {
      if (version === dialogVersion && $("action-dialog").open)
        showError("action-error", error.message);
    } finally {
      if (version === dialogVersion) $("action-submit").disabled = false;
    }
  });
  $("action-cancel").addEventListener("click", () =>
    $("action-dialog").close(),
  );
  $("action-dialog").addEventListener("close", () => restoreFocus(dialogFocus));
  function authorize(token) {
    actionToken = token;
    try {
      sessionStorage.setItem("nemocua-portal-action-token", token);
    } catch {
      /* In-memory access still works. */
    }
  }
  return {
    configure,
    authorize,
    authHeaders: () => (actionToken ? { "X-NemoCUA-Action": actionToken } : {}),
    agentButtons,
    taskActions,
    requestForm,
    recover,
  };
})();
