const path = require("path");
const { test, expect } = require("@playwright/test");

const sampleImagePath = path.resolve(
  __dirname,
  "../internal/upload/testdata/corpus/sample.png",
);

test.describe("visual regression snapshots", () => {
  test.skip(
    process.env.VISUAL_REGRESSION !== "1",
    "Set VISUAL_REGRESSION=1 to run visual snapshot assertions.",
  );

  test("idle layout snapshot", async ({ page }) => {
    await page.goto("/");
    await expect(page.locator(".shell")).toHaveScreenshot("idle-shell.png", {
      animations: "disabled",
      caret: "hide",
      scale: "css",
      maxDiffPixelRatio: 0.01,
    });
  });

  test("evaluating preview snapshot", async ({ page }) => {
    let releaseRoute;
    const releasePromise = new Promise((resolve) => {
      releaseRoute = resolve;
    });

    await page.route("**/api/classify", async (route) => {
      await releasePromise;
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          result: "hotdog",
          request_id: "visual-eval-1",
          model: "mock-model",
        }),
      });
    });

    await page.goto("/");
    await page.locator("#file-input").setInputFiles(sampleImagePath);

    await expect(page.locator("#preview-frame")).toHaveClass(/evaluating/);
    await expect(page.locator("#status-text")).toHaveText("Evaluating image...");
    await expect(page.locator("#preview-frame")).toHaveScreenshot(
      "evaluating-preview.png",
      {
        animations: "disabled",
        caret: "hide",
        scale: "css",
        maxDiffPixelRatio: 0.01,
      },
    );

    releaseRoute();
    await expect(page.locator("#hotdog-banner")).toHaveClass(/visible/);
  });

  test("hotdog overlay snapshot", async ({ page }) => {
    await page.route("**/api/classify", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          result: "hotdog",
          request_id: "visual-hotdog-1",
          model: "mock-model",
        }),
      });
    });

    await page.goto("/");
    await page.locator("#file-input").setInputFiles(sampleImagePath);

    await expect(page.locator("#hotdog-banner")).toHaveClass(/visible/);
    await expect(page.locator("#preview-frame")).toHaveScreenshot(
      "hotdog-overlay.png",
      {
        animations: "disabled",
        caret: "hide",
        scale: "css",
        maxDiffPixelRatio: 0.01,
      },
    );
  });

  test("not-hotdog overlay snapshot", async ({ page }) => {
    await page.route("**/api/classify", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          result: "not_hotdog",
          request_id: "visual-nothotdog-1",
          model: "mock-model",
        }),
      });
    });

    await page.goto("/");
    await page.locator("#file-input").setInputFiles(sampleImagePath);

    await expect(page.locator("#not-hotdog-banner")).toHaveClass(/visible/);
    await expect(page.locator("#preview-frame")).toHaveScreenshot(
      "not-hotdog-overlay.png",
      {
        animations: "disabled",
        caret: "hide",
        scale: "css",
        maxDiffPixelRatio: 0.01,
      },
    );
  });

  test("error with retry snapshot", async ({ page }) => {
    await page.route("**/api/classify", async (route) => {
      await route.fulfill({
        status: 429,
        contentType: "application/json",
        body: JSON.stringify({
          error: {
            code: "rate_limited",
            message: "Upload rate limit reached. Please retry later.",
          },
          request_id: "visual-error-1",
        }),
      });
    });

    await page.goto("/");
    await page.locator("#file-input").setInputFiles(sampleImagePath);

    await expect(page.locator("#error-box")).toHaveClass(/visible/);
    await expect(page.locator("#retry-btn")).toBeVisible();
    await expect(page.locator(".layout")).toHaveScreenshot("error-retry-layout.png", {
      animations: "disabled",
      caret: "hide",
      scale: "css",
      maxDiffPixelRatio: 0.01,
    });
  });
});
