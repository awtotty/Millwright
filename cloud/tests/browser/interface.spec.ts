import { test, expect, type Page } from "@playwright/test";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { defaultConfig } from "../../apps/server/settings";
const workers = (["build", "review", "repair"] as const).map((id) => ({
  id,
  name: {
    build: "Implementation",
    review: "Independent review",
    repair: "PR repair",
  }[id],
  purpose: "A registered factory worker.",
  script: "/factory/scripts/" + id,
  skills: [],
  pausePaths: [],
  flags: [],
  servicePatterns: [],
  status: "scheduled",
  scriptStatus: "available",
  paused: false,
  schedule: ["*/5 * * * *"],
  queueEntries: 0,
  quarantinedInputs: 0,
}));
async function fixtures(page: Page, unconfigured = false) {
  let messages = 0;
  let dispatchPaused = false;
  let revision = 0;
  const settings = {
    defaults: {
      ...defaultConfig,
      model: unconfigured ? null : { provider: "fixture", id: "model" },
    },
    overrides: {} as Record<string, typeof defaultConfig>,
  };
  await page.route("http://127.0.0.1:4310/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.startsWith("/api/")) {
      let data: unknown = {};
      if (path.endsWith("/execution/build/dispatch")) {
        dispatchPaused = route.request().postDataJSON().paused;
        return route.fulfill({
          json: {
            ownPaused: dispatchPaused,
            message: dispatchPaused
              ? "New launches paused. Running jobs continue."
              : "Dispatch resumed.",
          },
        });
      }
      if (path.endsWith("/execution/build/logs/worker.log"))
        return route.fulfill({
          json: {
            workerId: "build",
            name: "worker.log",
            source: "/test/worker.log",
            text: "fixture worker log",
            modifiedAt: new Date().toISOString(),
            warning: "Fixture log",
          },
        });
      if (path.endsWith("/execution"))
        return route.fulfill({
          json: {
            sampledAt: new Date().toISOString(),
            limitations: "Partial fixture execution evidence",
            running: [],
            workers: [
              {
                id: "build",
                name: "Implementation",
                supported: true,
                capacity: "Two shared slots",
                dispatch: {
                  supported: true,
                  ownPaused: dispatchPaused,
                  effectivePaused: dispatchPaused,
                  revision: (dispatchPaused ? "b" : "a").repeat(64),
                  blockers: [],
                },
                queue: {
                  total: 1,
                  limited: false,
                  items: [
                    {
                      id: "FAC-1.json",
                      kind: "delivery",
                      modifiedAt: new Date().toISOString(),
                      data: { id: "FAC-1" },
                    },
                  ],
                },
                failed: { total: 0, items: [], limited: false },
                completed: { total: 0, items: [], limited: false },
                logs: ["worker.log"],
              },
            ],
          },
        });
      if (path === "/api/models")
        return route.fulfill({
          json: [
            {
              provider: "fixture",
              id: "model",
              name: "Small model",
              thinking: ["off", "low"],
              authentication: "subscription",
            },
          ],
        });
      if (path === "/api/agent-settings") {
        if (route.request().method() === "PUT") {
          const body = route.request().postDataJSON();
          if (body.factoryId) {
            if (body.config) settings.overrides[body.factoryId] = body.config;
            else delete settings.overrides[body.factoryId];
          } else settings.defaults = body.config;
          revision++;
        }
        const factoryId = new URL(route.request().url()).searchParams.get(
          "factoryId",
        );
        const config =
          (factoryId && settings.overrides[factoryId]) || settings.defaults;
        return route.fulfill({
          json: {
            data: settings,
            config,
            revision: String(revision),
            sources: {
              model: "defaults",
              writeMode: "defaults",
              behavior: "defaults",
            },
            path: "/test/agent.json",
          },
        });
      }
      if (path === "/api/factories")
        data = [{ id: "demo", name: "Software factory", hostId: "local" }];
      else if (path.endsWith("/observations"))
        data = {
          workers,
          sampledAt: new Date().toISOString(),
          services: [],
          errors: [],
          note: "Fixture execution evidence",
        };
      else if (path.endsWith("/conversations"))
        data = {
          id: "conversation-test",
          model: "fixture/model",
          config: structuredClone(settings.defaults),
        };
      else if (path.endsWith("/messages")) {
        messages++;
        const chunks = [
          { type: "start", messageId: "assistant-test" },
          { type: "text-start", id: "text" },
          {
            type: "text-delta",
            id: "text",
            delta: "This factory has three registered workers.",
          },
          { type: "text-end", id: "text" },
          { type: "finish" },
        ];
        return route.fulfill({
          contentType: "text/event-stream",
          headers: { "x-vercel-ai-ui-message-stream": "v1" },
          body:
            chunks.map((c) => "data: " + JSON.stringify(c) + "\n\n").join("") +
            "data: [DONE]\n\n",
        });
      } else if (path.endsWith("/changes"))
        data = { mode: "direct", changes: [] };
      else
        data = {
          id: "demo",
          name: "Software factory",
          hostId: "local",
          workers,
          connections: ["GitHub · declared"],
          capabilities: {
            writeSources: settings.defaults.writeMode === "direct",
            directSchedules: settings.defaults.writeMode === "direct",
          },
          agent: settings.defaults,
          notes: "Fixture factory",
        };
      return route.fulfill({ json: data });
    }
    const file = resolve("dist", path === "/" ? "index.html" : path.slice(1));
    if (!file.startsWith(resolve("dist") + "/")) return route.abort();
    try {
      return route.fulfill({
        body: await readFile(file),
        contentType: path.endsWith(".js")
          ? "text/javascript"
          : path.endsWith(".css")
            ? "text/css"
            : "text/html",
      });
    } catch {
      return route.fulfill({ status: 404, body: "Not found" });
    }
  });
  return () => messages;
}
test("Graphite is fixed and navigation has no appearance or host info", async ({
  page,
}, info) => {
  await fixtures(page);
  await page.addInitScript(() => {
    localStorage.setItem(
      "millwright.colors",
      JSON.stringify({ scheme: "olive", accents: { graphite: "#ff0000" } }),
    );
    localStorage.setItem("millwright.style", "editorial");
  });
  await page.goto("http://127.0.0.1:4310");
  await expect(page.locator(".app-shell")).toHaveAttribute(
    "data-color-scheme",
    "graphite",
  );
  expect(
    await page
      .locator(".app-shell")
      .evaluate((el) => getComputedStyle(el).backgroundColor),
  ).toBe("rgb(23, 26, 27)");
  await expect(page.getByRole("region", { name: "Color scheme" })).toHaveCount(
    0,
  );
  await expect(page.getByText("LOCAL HOST", { exact: true })).toHaveCount(0);
  await expect(page.locator(".nav-links a")).toHaveCount(3);
  await page
    .getByRole("textbox", { name: "Message your factory agent" })
    .fill("Keep this draft");
  await page.getByRole("link", { name: /Factory definition/ }).click();
  await expect(
    page.getByRole("heading", { name: "Implementation", exact: true }),
  ).toBeVisible();
  await page.getByRole("link", { name: /Agent chat/ }).click();
  await expect(
    page.getByRole("textbox", { name: "Message your factory agent" }),
  ).toHaveValue("Keep this draft");
  await page.reload();
  await expect(page.locator(".app-shell")).toHaveAttribute(
    "data-color-scheme",
    "graphite",
  );
  await page.screenshot({
    path: info.outputPath("graphite.png"),
    fullPage: true,
  });
});
test("conversation survives navigation without another agent turn", async ({
  page,
}) => {
  const count = await fixtures(page);
  await page.goto("http://127.0.0.1:4310");
  await page
    .getByRole("textbox", { name: "Message your factory agent" })
    .fill("Explain my factory");
  await page.getByRole("button", { name: "Send ↑", exact: true }).click();
  await expect(
    page.getByText("This factory has three registered workers."),
  ).toBeVisible();
  await page.getByRole("link", { name: /Factory definition/ }).click();
  await page.getByRole("link", { name: /Agent chat/ }).click();
  await expect(
    page.getByText("This factory has three registered workers."),
  ).toBeVisible();
  expect(count()).toBe(1);
});
test("requires model setup before chat and configures it without an inference call", async ({
  page,
}) => {
  const count = await fixtures(page, true);
  await page.goto("http://127.0.0.1:4310");
  await expect(
    page.getByText("No model configured.", { exact: false }),
  ).toBeVisible();
  await expect(
    page.getByRole("textbox", { name: "Message your factory agent" }),
  ).toBeDisabled();
  await page
    .getByRole("link", { name: "Settings", exact: false })
    .first()
    .click();
  await expect(
    page.getByRole("heading", { name: "Agent settings" }),
  ).toBeVisible();
  await page
    .getByRole("combobox", { name: "Provider / model", exact: true })
    .selectOption("fixture/model");
  await page
    .getByRole("button", { name: "Save settings", exact: true })
    .click();
  await expect(
    page.getByText("Saved. Existing chats keep their current settings."),
  ).toBeVisible();
  expect(count()).toBe(0);
  await page
    .getByRole("button", { name: "Start new chat with saved settings" })
    .click();
  await page
    .getByRole("textbox", { name: "Message your factory agent" })
    .fill("Explain my factory");
  await page.getByRole("button", { name: "Send ↑", exact: true }).click();
  await expect(page.locator(".conversation-header")).toContainText(
    "fixture/model",
  );
  expect(count()).toBe(1);
});
test("saved permissions apply to a new chat, not an existing conversation", async ({
  page,
}) => {
  await fixtures(page);
  await page.goto("http://127.0.0.1:4310");
  await page
    .getByRole("textbox", { name: "Message your factory agent" })
    .fill("Explain my factory");
  await page.getByRole("button", { name: "Send ↑", exact: true }).click();
  await expect(page.locator(".conversation-header")).toContainText("direct");
  await page
    .getByRole("link", { name: /Settings/ })
    .first()
    .click();
  await page
    .getByRole("combobox", { name: "Factory write access", exact: true })
    .selectOption("inspect");
  await page
    .getByRole("button", { name: "Save settings", exact: true })
    .click();
  await expect(
    page.getByText("Saved. Existing chats keep their current settings."),
  ).toBeVisible();
  await page.getByRole("link", { name: /Agent chat/ }).click();
  await expect(page.locator(".conversation-header")).toContainText("direct");
  await page
    .getByRole("link", { name: /Settings/ })
    .first()
    .click();
  await page
    .getByRole("button", { name: "Start new chat with saved settings" })
    .click();
  await expect(page.locator(".authority-note")).toContainText("Inspect only");
});
test("execution view exposes delivery evidence, logs and confirmed pause/resume", async ({
  page,
}) => {
  await fixtures(page);
  await page.goto("http://127.0.0.1:4310");
  await page.getByRole("link", { name: /Factory definition/ }).click();
  await page.getByRole("tab", { name: "Execution", exact: true }).click();
  await expect(page.getByText("Delivery entries: 1")).toBeVisible();
  page.on("dialog", (dialog) => void dialog.accept());
  await page
    .getByRole("button", { name: "Pause dispatch", exact: true })
    .click();
  await expect(
    page.getByRole("button", { name: "Resume dispatch", exact: true }),
  ).toBeVisible();
  await page.getByText("Logs · 1", { exact: true }).click();
  await page.getByRole("button", { name: "worker.log", exact: true }).click();
  await expect(
    page.getByText("fixture worker log", { exact: true }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: "Resume dispatch", exact: true })
    .click();
  await expect(
    page.getByRole("button", { name: "Pause dispatch", exact: true }),
  ).toBeVisible();
});
test("mobile Graphite layout fits without horizontal overflow", async ({
  page,
}, info) => {
  await fixtures(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("http://127.0.0.1:4310");
  await expect(
    page.getByRole("heading", { name: "Factory chat" }),
  ).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.screenshot({
    path: info.outputPath("mobile-graphite.png"),
    fullPage: true,
  });
});
