// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
const assert = require("node:assert/strict");
const { chromium } = require(process.env.NEMOCUA_PORTAL_PLAYWRIGHT);

async function waitActions(page) {
  await page.waitForFunction(
    () =>
      [...document.querySelectorAll("#operations .operation")].length > 0 &&
      ![...document.querySelectorAll("#operations .operation")].some((n) =>
        n.textContent.includes("in progress"),
      ),
  );
}

async function prepareStartTask(page, id) {
  await page
    .locator(".agent-card")
    .filter({
      has: page.getByRole("heading", { name: "native-agent", exact: true }),
    })
    .getByRole("button", { name: "Start task", exact: true })
    .click();
  await page.getByLabel("Task ID", { exact: true }).fill(id);
  await page
    .getByLabel("Instructions", { exact: true })
    .fill("Ask for a label, then request permission to save it.");
  assert.equal(
    await page
      .getByLabel("Approve all future tool calls for this task")
      .isChecked(),
    false,
  );
  return page
    .locator("#action-dialog")
    .getByRole("button", { name: "Start task", exact: true });
}

async function startTask(page, id) {
  const submit = await prepareStartTask(page, id);
  await submit.click();
  await page.locator("#task-title").filter({ hasText: id }).waitFor();
  await page
    .getByText("Which label: blue or green?", { exact: true })
    .waitFor();
}

async function answer(page) {
  await page.getByLabel("Your answer", { exact: true }).fill("blue");
  await page
    .getByRole("button", { name: "Send response", exact: true })
    .click();
  await page
    .getByText("Approve the sandbox file write?", { exact: true })
    .waitFor();
  assert.match(
    await page.locator(".approval-call pre").textContent(),
    /9007199254740993/,
  );
}

async function checkOperationRecovery(page) {
  let blocked = true;
  let submissions = 0;
  await page.route("**/api/agents/*/actions", async (route) => {
    submissions++;
    await route.continue();
  });
  await page.route("**/api/operations/*", async (route) => {
    if (blocked) await route.abort("failed");
    else await route.continue();
  });
  const submit = await prepareStartTask(page, "recovery-flow");
  await submit.click();
  const checkRetained = () =>
    page.waitForFunction(
      () =>
        document
          .querySelector("#operations")
          .textContent.includes("Action status is unknown") &&
        JSON.parse(
          sessionStorage.getItem("nemocua-portal-operations") || "[]",
        ).some((operation) => operation.task_id === "recovery-flow"),
    );
  await checkRetained();
  await page.reload();
  await checkRetained();
  blocked = false;
  await page.clock.fastForward(3000);
  await page.waitForFunction(
    () =>
      JSON.parse(sessionStorage.getItem("nemocua-portal-operations") || "[]")
        .length === 0,
  );
  assert.equal(submissions, 1, "reload must not replay the task action");
  await page.unroute("**/api/agents/*/actions");
  await page.unroute("**/api/operations/*");
}

async function checkMissingOperation(page) {
  let submissions = 0;
  await page.route("**/api/agents/*/actions", async (route) => {
    submissions++;
    await route.continue();
  });
  await page.route("**/api/operations/*", (route) =>
    route.fulfill({
      status: 404,
      contentType: "text/plain",
      body: "Operation record unavailable.",
    }),
  );
  const submit = await prepareStartTask(page, "missing-flow");
  await submit.click();
  await page
    .locator("#action-error")
    .filter({ hasText: "Action outcome is unknown" })
    .waitFor();
  const checkCleared = () =>
    page.waitForFunction(
      () =>
        document
          .querySelector("#operations")
          .textContent.includes("Action outcome is unknown") &&
        JSON.parse(sessionStorage.getItem("nemocua-portal-operations") || "[]")
          .length === 0,
    );
  await checkCleared();
  assert.equal(
    await page.getByLabel("Task ID", { exact: true }).inputValue(),
    "missing-flow",
  );
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await page.evaluate(() =>
    sessionStorage.setItem(
      "nemocua-portal-operations",
      JSON.stringify([
        {
          id: "expired-operation",
          agent_id: "native-agent",
          task_id: "expired-task",
          action: "pause",
          state: "running",
        },
      ]),
    ),
  );
  await page.reload();
  await checkCleared();
  await page
    .locator(".agent-card")
    .filter({
      has: page.getByRole("heading", { name: "native-agent", exact: true }),
    })
    .getByRole("button", { name: "Start task", exact: true })
    .waitFor({ state: "visible" });
  assert.equal(submissions, 1, "unknown outcome must not replay the action");
  await page.unroute("**/api/agents/*/actions");
  await page.unroute("**/api/operations/*");
}

async function checkSlowDetailCleanup(page) {
  let release;
  let readStarted;
  const hold = new Promise((resolve) => {
    release = resolve;
  });
  const started = new Promise((resolve) => {
    readStarted = resolve;
  });
  const pattern = "**/api/agents/native-agent/tasks/control-flow";
  await page.route(pattern, async (route) => {
    readStarted();
    await hold;
    await route.continue();
  });
  try {
    await page
      .getByRole("button", { name: "Send correction", exact: true })
      .click();
    await page
      .getByLabel("Correction", { exact: true })
      .fill("Refresh regression correction.");
    await page
      .locator("#action-dialog")
      .getByRole("button", { name: "Send correction", exact: true })
      .click();
    await started;
    await page.waitForFunction(
      () =>
        !document.querySelector("#action-dialog").open &&
        JSON.parse(sessionStorage.getItem("nemocua-portal-operations") || "[]")
          .length === 0,
      null,
      { timeout: 5000 },
    );
    assert.equal(
      await page
        .getByRole("button", { name: "Send correction", exact: true })
        .isEnabled(),
      true,
    );
  } finally {
    release();
    await page.unrouteAll({ behavior: "wait" });
  }
  await page
    .locator("#task-dialog")
    .getByText("Refresh regression correction.", { exact: false })
    .waitFor();
}

async function main() {
  const browser = await chromium.launch({
    headless: true,
    ...(process.env.NEMOCUA_PORTAL_CHROMIUM
      ? { executablePath: process.env.NEMOCUA_PORTAL_CHROMIUM }
      : {}),
  });
  try {
    const page = await browser.newPage({
      viewport: { width: 1440, height: 1000 },
    });
    await page.clock.install();
    const errors = [];
    let expectPollingErrors = false;
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (message) => {
      if (
        message.type() === "error" &&
        !(
          expectPollingErrors &&
          [
            "Failed to load resource: net::ERR_FAILED",
            "Failed to load resource: the server responded with a status of 404 (Not Found)",
          ].includes(message.text())
        )
      )
        errors.push(message.text());
    });
    await page.goto(process.argv[2]);
    await page.locator("#stat-agents").filter({ hasText: "2" }).waitFor();
    expectPollingErrors = true;
    await checkOperationRecovery(page);
    await checkMissingOperation(page);
    expectPollingErrors = false;
    await startTask(page, "control-flow");
    await checkSlowDetailCleanup(page);
    const reply = page.getByLabel("Your answer", { exact: true });
    await reply.fill("draft label");
    await reply.focus();
    await reply.evaluate((n) => n.setSelectionRange(3, 5));
    const poll = page.waitForResponse((r) =>
      new URL(r.url()).pathname.endsWith("/tasks/control-flow"),
    );
    await page.clock.fastForward(15000);
    await poll;
    await page.waitForFunction(
      () =>
        document.querySelector('textarea[name="message"]')?.value ===
          "draft label" &&
        document.activeElement ===
          document.querySelector('textarea[name="message"]'),
    );
    assert.equal(await reply.inputValue(), "draft label");
    await answer(page);
    if (process.env.NEMOCUA_PORTAL_CONTROLS_SCREENSHOT)
      await page.screenshot({
        path: process.env.NEMOCUA_PORTAL_CONTROLS_SCREENSHOT,
      });
    await page
      .getByRole("button", { name: "Approve tool use", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Pause task", exact: true })
      .waitFor();
    await page.getByRole("button", { name: "Pause task", exact: true }).click();
    await page
      .getByRole("button", { name: "Resume task", exact: true })
      .waitFor();
    await page
      .getByRole("button", { name: "Resume task", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Send correction", exact: true })
      .waitFor();
    await page
      .getByRole("button", { name: "Send correction", exact: true })
      .click();
    await page
      .getByLabel("Correction", { exact: true })
      .fill("Keep the original output.");
    await page
      .locator("#action-dialog")
      .getByRole("button", { name: "Send correction", exact: true })
      .click();
    await page
      .locator("#task-dialog")
      .getByText("Correction: Keep the original output.", { exact: false })
      .waitFor();
    await page.getByRole("button", { name: "Stop task", exact: true }).click();
    await page.getByRole("button", { name: "Cancel", exact: true }).click();
    assert.equal(
      await page.locator("#action-dialog").evaluate((d) => d.open),
      false,
    );
    await page.getByRole("button", { name: "Stop task", exact: true }).click();
    await page
      .locator("#action-dialog")
      .getByRole("button", { name: "Stop task", exact: true })
      .click();
    await page
      .locator("#detail-body .detail-meta .badge")
      .filter({ hasText: "stopped" })
      .waitFor();
    await page.keyboard.press("Escape");
    await startTask(page, "deny-flow");
    await answer(page);
    await page
      .getByRole("button", { name: "Deny tool use", exact: true })
      .click();
    await page.getByText("Tool use denied.", { exact: true }).waitFor();
    await page.keyboard.press("Escape");
    await page
      .locator(".agent-card")
      .filter({
        has: page.getByRole("heading", { name: "native-agent", exact: true }),
      })
      .getByRole("button", { name: "Start task", exact: true })
      .click();
    await page.getByLabel("Task ID", { exact: true }).fill("reject-task");
    await page
      .getByLabel("Instructions", { exact: true })
      .fill("Keep these instructions after an error.");
    await page
      .locator("#action-dialog")
      .getByRole("button", { name: "Start task", exact: true })
      .click();
    await page
      .locator("#action-error")
      .filter({ hasText: "Fixture rejected" })
      .waitFor();
    assert.equal(
      await page.getByLabel("Instructions", { exact: true }).inputValue(),
      "Keep these instructions after an error.",
    );
    await page.getByRole("button", { name: "Cancel", exact: true }).click();
    await page
      .locator(".agent-card")
      .filter({
        has: page.getByRole("heading", { name: "codex-agent", exact: true }),
      })
      .getByRole("button", { name: "Start task", exact: true })
      .click();
    assert.equal(
      await page
        .getByLabel("Approve all future tool calls for this task")
        .count(),
      0,
    );
    await page.getByRole("button", { name: "Cancel", exact: true }).click();
    assert.deepEqual(errors, []);
    console.log(
      "Control browser checks passed: start, feedback and continue, exact approval arguments, approve, deny, pause, resume, correction, stop confirmation, drafts, errors, runtime policy, and status recovery across reload without replay, missing-operation cleanup, and action cleanup during a stalled detail refresh.",
    );
  } finally {
    await browser.close();
  }
}
main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
