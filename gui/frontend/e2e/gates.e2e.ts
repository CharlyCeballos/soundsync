import fs from "node:fs";
import path from "node:path";
import { test, expect, english } from "./fixtures";

const filledEnv =
  "SPOTIFY_CLIENT_ID=0123456789abcdef0123456789abcdef\n" +
  "GOOGLE_CLIENT_ID=123-abc.apps.googleusercontent.com\n" +
  "GOOGLE_CLIENT_SECRET=e2e-secret-not-a-real-one\n";

test.describe("without a settings file", () => {
  test.use({ scenario: "noconfig" });

  test("creates the file, then moves on by itself once it is filled", async ({ page, app }) => {
    await english(page);
    await expect(page.getByRole("heading", { name: "Set up your Spotify and Google apps" })).toBeVisible();
    await expect(page.getByRole("main").getByText("Not created yet")).toBeVisible(); // the options panel says it too

    await page.getByRole("button", { name: "Create the settings file" }).click();
    await expect(page.getByText("SPOTIFY_CLIENT_ID", { exact: true })).toBeVisible();
    await expect(page.getByText("Missing")).toHaveCount(3); // the two IDs and the secret
    const world = await app.state();
    expect(world.opened).toContain(path.join(world.dir, ".env"));
    const created = fs.readFileSync(path.join(world.dir, ".env"), "utf8");
    expect(created).toContain("SPOTIFY_REDIRECT_URI=http://127.0.0.1:8888/callback");

    // A secret pasted short is caught here, before any browser opens (todo P.4).
    fs.writeFileSync(path.join(world.dir, ".env"), filledEnv.replace("e2e-secret-not-a-real-one", "GOCS"));
    await page.evaluate(() => window.dispatchEvent(new Event("focus")));
    await expect(page.getByText("Not valid")).toHaveCount(1);
    await expect(page.getByText("GOOGLE_CLIENT_SECRET looks incomplete (4 characters)")).toBeVisible();
    await expect(page.getByText("Some values don't look right")).toBeVisible();
    await expect(page.getByText("Fill in the empty values")).toHaveCount(0);
    await expect(page.getByRole("heading", { name: "Set up your Spotify and Google apps" })).toBeVisible();

    // The user fills the file in an editor and comes back to the window.
    fs.writeFileSync(path.join(world.dir, ".env"), filledEnv);
    await page.evaluate(() => window.dispatchEvent(new Event("focus")));
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();
  });
});

test.describe("before consent", () => {
  test.use({ scenario: "nopolicy" });

  test("explains the data use and waits for an explicit yes", async ({ page, app }) => {
    await english(page);
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();
    for (const name of ["Terms of use", "Privacy policy", "YouTube Terms of Service", "Google Privacy Policy"]) {
      await expect(page.getByRole("main").getByRole("link", { name, exact: true })).toBeVisible();
    }
    await page.getByRole("button", { name: "Not now" }).click();
    await expect(page.getByText("can't connect without your agreement")).toBeVisible();

    // A link opens in the system browser, never inside the window.
    await page.getByRole("main").getByRole("link", { name: "YouTube Terms of Service", exact: true }).click();
    expect((await app.state()).opened).toContain("https://www.youtube.com/t/terms");
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();

    await page.getByRole("button", { name: "I agree, continue" }).click();
    await expect(page.getByRole("heading", { name: "Connect your Spotify account" })).toBeVisible();
  });
});

// Review of round 4: focus moves only when the focused control disappears.
// Clicking empty space and coming back from the editor must not scroll the
// page back up to the heading.
test.describe("focus on the setup screen", () => {
  test.use({ scenario: "noconfig", viewport: { width: 900, height: 480 } });

  test("a click on empty space keeps the scroll position", async ({ page }) => {
    await english(page);
    await page.getByRole("button", { name: "Create the settings file" }).click();
    await expect(page.getByText("SPOTIFY_CLIENT_ID", { exact: true })).toBeVisible();
    await page.getByText("GOOGLE_REDIRECT_URI", { exact: true }).scrollIntoViewIfNeeded();
    const scrolled = await page.evaluate(() => document.querySelector("main")!.scrollTop || window.scrollY);
    expect(scrolled).toBeGreaterThan(0);
    await page.getByText("GOOGLE_REDIRECT_URI", { exact: true }).click(); // plain text: focus goes to <body>
    await page.evaluate(() => window.dispatchEvent(new Event("focus"))); // back from the editor: re-render
    await page.waitForTimeout(300);
    expect(await page.evaluate(() => document.querySelector("main")!.scrollTop || window.scrollY)).toBe(scrolled);
    await expect(page.getByRole("heading", { name: "Set up your Spotify and Google apps" })).not.toBeFocused();
  });
});
