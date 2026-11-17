// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

const assert = require("node:assert/strict");
const { chromium } = require(process.env.NEMOCUA_PORTAL_PLAYWRIGHT);

async function poll(page) {
  const response = page.waitForResponse(
    (response) => new URL(response.url()).pathname === "/api/agents",
  );
  await page.clock.fastForward(15000);
  await response;
  await page.waitForFunction(
    () => !document.querySelector("#refresh").disabled,
  );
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
      viewport: { width: 1440, height: 1100 },
    });
    await page.clock.install();
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    page.on("console", (message) => {
      if (message.type() === "error") errors.push(message.text());
    });
    await page.goto(process.argv[2]);
    await page.locator("#stat-agents").filter({ hasText: "2" }).waitFor();
    const cookieOnly = await page.request.get(
      new URL("/api/agents", page.url()).href,
    );
    assert.equal(
      cookieOnly.status(),
      403,
      "a cookie alone must not authorize monitoring reads",
    );
    await page.locator("#stat-agents").filter({ hasText: "2" }).waitFor();
    assert.equal(
      new URL(page.url()).hash,
      "",
      "bootstrap token must leave browser history",
    );
    assert.equal(await page.locator(".agent-card").count(), 3);
    assert.equal(await page.locator("#stat-waiting").textContent(), "1");
    assert.equal(await page.locator("#tasks tr").count(), 25);
    const firstTask = page.getByRole("button", {
      name: "task-00",
      exact: true,
    });
    await firstTask.focus();
    const originalLink = await firstTask.elementHandle();
    await poll(page);
    assert.equal(
      await originalLink.evaluate(
        (node) => node.isConnected && node === document.activeElement,
      ),
      true,
      "unchanged polls must retain the focused task link",
    );
    await page.route("**/api/agents", async (route) => {
      const response = await route.fetch();
      const snapshot = await response.json();
      snapshot.agents[0].tasks[0].revision++;
      await route.fulfill({ json: snapshot });
    });
    await poll(page);
    assert.equal(
      await firstTask.evaluate((node) => node === document.activeElement),
      true,
      "changed polls must restore focus to the same task",
    );
    await page.unroute("**/api/agents");
    await page.locator("#next").click();
    assert.match(await page.locator("#page-info").textContent(), /26–50 of 63/);
    await page.locator("#search").fill("task-62");
    assert.equal(await page.locator("#tasks tr").count(), 1);
    await page.locator("#search").fill("");
    await page.locator("#state-filter").selectOption("waiting");
    assert.equal(await page.locator("#tasks tr").count(), 1);
    await page.getByRole("button", { name: "task-01", exact: true }).click();
    await page.getByText("The report was saved.", { exact: true }).waitFor();
    assert.equal(await page.locator(".step").count(), 2);
    await page.getByText("Which report?", { exact: true }).waitFor();
    await page.locator("#events-panel > summary").click();
    await page
      .locator(".event summary")
      .filter({ hasText: "tool_finished" })
      .waitFor();
    await page.locator(".event summary").click();
    assert.equal(await page.evaluate(() => window.injected), undefined);
    const eventPoll = page.waitForResponse((response) => {
      const url = new URL(response.url());
      return (
        url.pathname.endsWith("/events") &&
        url.searchParams.get("after") === "100"
      );
    });
    await poll(page);
    await eventPoll;
    await page.waitForFunction(
      () => !document.querySelector("#refresh-events").disabled,
    );
    assert.equal(
      await page.locator(".event[open]").count(),
      1,
      "an empty event poll must keep expanded records open",
    );
    await page.keyboard.press("Escape");
    assert.equal(
      await page.locator("#task-dialog").evaluate((dialog) => dialog.open),
      false,
    );
    await page.waitForFunction(
      () =>
        document.activeElement?.dataset.focusKey === "task/linux-agent/task-01",
    );
    assert.equal(
      await page
        .getByRole("button", { name: "task-01", exact: true })
        .evaluate((node) => node === document.activeElement),
      true,
      "closing a task after a refresh must restore keyboard focus",
    );
    await page.locator("#state-filter").selectOption("");
    await page.locator("#search").fill("onerror");
    assert.equal(await page.locator("#tasks img").count(), 0);
    assert.match(await page.locator(".task-query").textContent(), /<img/);
    await page.locator("#search").fill("");
    await page.locator("#agent-filter").selectOption("windows-agent");
    await page.locator("#task-empty").waitFor();
    await page.locator("#agent-filter").selectOption("");
    await page.setViewportSize({ width: 390, height: 844 });
    if (
      await page.evaluate(
        () => document.documentElement.scrollWidth > innerWidth,
      )
    ) {
      console.log(
        await page.evaluate(() =>
          [...document.querySelectorAll("body *")]
            .filter((node) => node.getBoundingClientRect().right > innerWidth)
            .slice(0, 12)
            .map((node) => [
              node.tagName,
              node.className,
              node.getBoundingClientRect().right,
            ]),
        ),
      );
    }
    assert.equal(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
      true,
      "mobile page must not overflow",
    );
    await page.setViewportSize({ width: 1440, height: 1100 });
    if (process.env.NEMOCUA_PORTAL_SCREENSHOT)
      await page.evaluate(() => {
        document.activeElement.blur();
        scrollTo(0, 0);
      });
    if (process.env.NEMOCUA_PORTAL_SCREENSHOT)
      await page.screenshot({
        path: process.env.NEMOCUA_PORTAL_SCREENSHOT,
      });
    await page.route("**/api/agents", (route) =>
      route.fulfill({ status: 502, body: "Agent connection failed" }),
    );
    await page.locator("#refresh").click();
    await page
      .locator("#error")
      .filter({ hasText: "last successful snapshot" })
      .waitFor();
    assert.equal(
      await page.locator(".agent-card").count(),
      3,
      "failed refresh must preserve the snapshot",
    );
    await page.unroute("**/api/agents");
    await page.route("**/api/agents", (route) =>
      route.fulfill({
        json: { agents: [], checked_at: new Date().toISOString() },
      }),
    );
    await page.locator("#refresh").click();
    await page.getByText(/No registered agents yet/).waitFor();
    assert.equal(await page.locator("#tasks tr").count(), 0);
    await page.unroute("**/api/agents");
    await page.route("**/api/agents", (route) =>
      route.fulfill({ status: 502, body: "Agent connection failed" }),
    );
    await page.locator("#refresh").click();
    await page
      .locator("#error")
      .filter({ hasText: "Agent connection failed" })
      .waitFor();
    await page.unroute("**/api/agents");
    await page.route("**/api/agents", (route) =>
      route.fulfill({
        json: { agents: [], checked_at: new Date().toISOString() },
      }),
    );
    await page.locator("#refresh").click();
    await page.getByText(/No registered agents yet/).waitFor();
    // Expected failed HTTP responses are logged by Chromium itself.
    const unexpected = errors.filter(
      (message) => !message.includes("502 (Bad Gateway)"),
    );
    assert.deepEqual(unexpected, []);
    console.log(
      "Browser checks passed: authentication, agents, search, filters, pagination, task details, event cursors, automatic polling, keyboard focus, XSS, mobile, stale and empty states.",
    );
  } finally {
    await browser.close();
  }
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
