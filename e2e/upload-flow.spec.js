const path = require("path");
const { test, expect } = require("@playwright/test");

const sampleImagePath = path.resolve(
  __dirname,
  "../internal/upload/testdata/corpus/sample.png",
);

test("shows evaluating state and hotdog overlay on successful classification", async ({
  page,
}) => {
  let classifyRequests = 0;

  await page.route("**/api/classify", async (route) => {
    classifyRequests += 1;
    await page.waitForTimeout(400);
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        result: "hotdog",
        request_id: "req-e2e-1",
        model: "mock-model",
      }),
    });
  });

  await page.goto("/");
  await page.locator("#file-input").setInputFiles(sampleImagePath);

  await expect(page.locator("#preview-wrap")).toHaveClass(/visible/);
  await expect(page.locator("#preview-frame")).toHaveClass(/evaluating/);
  await expect(page.locator("#status-text")).toHaveText("Evaluating image...");

  await expect(page.locator("#hotdog-banner")).toHaveClass(/visible/);
  await expect(page.locator("#status-text")).toHaveText("Result: Hotdog");
  await expect(page.locator("#preview-frame")).not.toHaveClass(/evaluating/);

  expect(classifyRequests).toBe(1);
});

test("shows not hotdog overlay when classifier returns not_hotdog", async ({
  page,
}) => {
  await page.route("**/api/classify", async (route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        result: "not_hotdog",
        request_id: "req-e2e-2",
        model: "mock-model",
      }),
    });
  });

  await page.goto("/");
  await page.locator("#file-input").setInputFiles(sampleImagePath);

  await expect(page.locator("#not-hotdog-banner")).toHaveClass(/visible/);
  await expect(page.locator("#status-text")).toHaveText("Result: Not hotdog");
  await expect(page.locator("#preview-frame")).not.toHaveClass(/evaluating/);
});

test("shows error state and can retry after rate limit failure", async ({
  page,
}) => {
  let callCount = 0;
  await page.route("**/api/classify", async (route) => {
    callCount += 1;
    if (callCount === 1) {
      await route.fulfill({
        status: 429,
        contentType: "application/json",
        body: JSON.stringify({
          error: {
            code: "rate_limited",
            message: "Upload rate limit reached. Please retry later.",
          },
          request_id: "req-e2e-3",
        }),
      });
      return;
    }

    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        result: "hotdog",
        request_id: "req-e2e-4",
        model: "mock-model",
      }),
    });
  });

  await page.goto("/");
  await page.locator("#file-input").setInputFiles(sampleImagePath);

  await expect(page.locator("#error-box")).toHaveClass(/visible/);
  await expect(page.locator("#error-box")).toHaveText(
    "Upload rate limit reached. Please wait and try again.",
  );
  await expect(page.locator("#status-text")).toHaveText("Classification failed.");
  await expect(page.locator("#retry-btn")).toBeVisible();

  await page.locator("#retry-btn").click();

  await expect(page.locator("#error-box")).not.toHaveClass(/visible/);
  await expect(page.locator("#hotdog-banner")).toHaveClass(/visible/);
  await expect(page.locator("#status-text")).toHaveText("Result: Hotdog");
  expect(callCount).toBe(2);
});
