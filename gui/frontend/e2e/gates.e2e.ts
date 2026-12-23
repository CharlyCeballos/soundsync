import fs from "node:fs";
import path from "node:path";
import { test, expect, english, language, spentToday } from "./fixtures";

const spotifyID = "0123456789abcdef0123456789abcdef";
const googleID = "123-abc.apps.googleusercontent.com";
const googleSecret = "e2e-secret-not-a-real-one";
const filledEnv = `SPOTIFY_CLIENT_ID=${spotifyID}\nGOOGLE_CLIENT_ID=${googleID}\nGOOGLE_CLIENT_SECRET=${googleSecret}\n`;
const googleFile = (type: "installed" | "web") => JSON.stringify({ [type]: { client_id: googleID, client_secret: googleSecret } });

const byHand = (page: import("@playwright/test").Page) => page.getByText("Edit the settings file by hand").click();

test.describe("without a settings file", () => {
  test.use({ scenario: "noconfig" });

  test("saves what is typed, one client at a time, and moves on", async ({ page, app }) => {
    await english(page);
    const save = page.getByRole("button", { name: /^Save/ });
    const spotify = page.getByLabel("Spotify Client ID");
    await expect(page.getByText("Still missing: Spotify Client ID, Google Client ID, and Google client secret.")).toBeVisible();
    await expect(save).toBeDisabled();

    // Wrong only once the user is done with the field; right at once.
    await spotify.fill("0123");
    await expect(page.getByText("It should be 32 characters")).toHaveCount(0);
    await spotify.blur();
    await expect(page.getByText("It should be 32 characters")).toBeVisible();
    await expect(save).toBeDisabled();
    await spotify.fill(`  ${spotifyID} `);
    await expect(page.getByRole("img", { name: "Looks right" })).toHaveCount(1);
    await expect(page.getByText("It should be 32 characters")).toHaveCount(0);
    await save.click();
    await expect(page.getByRole("region", { name: "Spotify app" }).getByText("Ready")).toBeVisible();
    await expect(spotify).toHaveValue("");
    await expect(page.getByText("Still missing: Google Client ID and Google client secret.")).toBeVisible();

    const secret = page.getByLabel("Google client secret", { exact: true });
    await expect(secret).toHaveAttribute("type", "password");
    await page.getByLabel("Google Client ID").fill(googleID);
    await secret.fill(googleSecret);
    await page.getByRole("button", { name: "Show the client secret" }).click();
    await expect(secret).toHaveAttribute("type", "text");
    await secret.press("Enter");
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();

    const saved = fs.readFileSync(path.join((await app.state()).dir, ".env"), "utf8");
    for (const line of filledEnv.trim().split("\n")) expect(saved).toContain(line);
    expect(saved).toContain("SPOTIFY_REDIRECT_URI=http://127.0.0.1:8888/callback"); // the rest of the example stays
  });

  test("creates the file, then moves on by itself once it is filled", async ({ page, app }) => {
    await english(page);
    await expect(page.getByRole("heading", { name: "Set up your Spotify and Google apps" })).toBeVisible();
    await byHand(page);
    await expect(page.getByRole("main").getByText("Not created yet")).toBeVisible(); // the options panel says it too

    await page.getByRole("button", { name: "Create the settings file" }).click();
    await expect(page.getByText("SPOTIFY_CLIENT_ID", { exact: true })).toBeVisible();
    const found = page.getByRole("list", { name: "What Soundsync found" });
    await expect(found.getByText("Missing")).toHaveCount(3); // the two IDs and the secret
    const world = await app.state();
    expect(world.opened).toContain(path.join(world.dir, ".env"));
    const created = fs.readFileSync(path.join(world.dir, ".env"), "utf8");
    expect(created).toContain("SPOTIFY_REDIRECT_URI=http://127.0.0.1:8888/callback");

    // A secret pasted short is caught here, before any browser opens (todo P.4).
    fs.writeFileSync(path.join(world.dir, ".env"), filledEnv.replace("e2e-secret-not-a-real-one", "GOCS"));
    await page.evaluate(() => window.dispatchEvent(new Event("focus")));
    await expect(found.getByText("Not valid")).toHaveCount(1);
    await expect(page.getByText("GOOGLE_CLIENT_SECRET looks incomplete (4 characters)")).toBeVisible();
    await expect(page.getByText("Some values don't look right")).toBeVisible();
    await expect(page.getByText("Fill in the empty values")).toHaveCount(0);
    // The explanation follows the language (todo R.28).
    await language(page, "Español");
    await expect(page.getByText("GOOGLE_CLIENT_SECRET parece incompleto (4 caracteres)")).toBeVisible();
    await language(page, "English");
    await expect(page.getByRole("heading", { name: "Set up your Spotify and Google apps" })).toBeVisible();

    // The user fills the file in an editor and comes back to the window.
    fs.writeFileSync(path.join(world.dir, ".env"), filledEnv);
    await page.evaluate(() => window.dispatchEvent(new Event("focus")));
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();
  });
});

test.describe("Google's file", () => {
  // Wails answers a refused call with a 422, which the browser logs.
  test.use({ scenario: "noconfig", ignoreErrors: [/status of 422/] });

  test("a file of another kind says what to do; the right one is enough", async ({ page, app }) => {
    await english(page);
    const chosen = path.join((await app.state()).dir, "chosen.json"); // what the e2e build's dialog answers
    const google = page.getByRole("region", { name: "Google client" });

    fs.writeFileSync(chosen, googleFile("web"));
    await page.getByRole("button", { name: "Import the JSON file" }).click();
    await expect(page.getByRole("alert")).toContainText("create one of type Desktop app");
    await expect(google.getByText("Missing")).toBeVisible();

    fs.writeFileSync(chosen, googleFile("installed"));
    await page.getByRole("button", { name: "Import the JSON file" }).click();
    await expect(google.getByText("Ready")).toBeVisible();
    await expect(page.getByRole("alert")).toHaveCount(0);
    await expect(page.getByText("Still missing: Spotify Client ID.")).toBeVisible();

    await page.getByLabel("Spotify Client ID").fill(spotifyID);
    await page.getByRole("button", { name: "Save and continue" }).click();
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();
  });
});

test.describe("a settings file that cannot be read", () => {
  test.use({ scenario: "noconfig", ignoreErrors: [/status of 422/] });

  test("is explained without quoting it, and never overwritten", async ({ page, app }) => {
    const file = path.join((await app.state()).dir, ".env");
    const broken = `GOOGLE_CLIENT_SECRET='${googleSecret}\n`; // the closing quote is missing
    fs.writeFileSync(file, broken);
    await english(page);
    await page.evaluate(() => window.dispatchEvent(new Event("focus")));

    // It opens by itself: the form cannot fix this one (todo I.17).
    await expect(page.getByText("has a line Soundsync cannot read")).toBeVisible();
    await expect(page.getByRole("button", { name: "Open the file" })).toBeVisible();

    await page.getByLabel("Spotify Client ID").fill(spotifyID);
    await page.getByRole("button", { name: /^Save/ }).click();
    await expect(page.getByRole("alert")).toContainText("has a line Soundsync cannot read");
    await expect(page.getByLabel("Spotify Client ID")).toHaveValue(spotifyID); // still there to try again
    await expect(page.getByText(googleSecret)).toHaveCount(0);
    expect(fs.readFileSync(file, "utf8")).toBe(broken);
  });
});

test.describe("before consent", () => {
  test.use({ scenario: "nopolicy" });

  test("explains the data use and waits for an explicit yes", async ({ page, app }) => {
    // The longest language, and still nothing to scroll in the smallest window.
    await language(page, "Español");
    await expect(page.getByRole("button", { name: "Acepto, continuar" })).toBeInViewport({ ratio: 1 });
    await english(page);
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();
    for (const name of ["Terms of use", "Privacy policy", "YouTube Terms of Service", "Google Privacy Policy"]) {
      await expect(page.getByRole("main").getByRole("link", { name, exact: true })).toBeVisible();
    }
    await page.getByRole("button", { name: "Not now" }).click();
    await expect(page.getByText("can't connect without your agreement")).toBeVisible();

    // A link opens in the system browser, never inside the window.
    await page.getByRole("main").getByRole("link", { name: "YouTube Terms of Service", exact: true }).click();
    await expect.poll(async () => (await app.state()).opened).toContain("https://www.youtube.com/t/terms");
    await expect(page.getByRole("heading", { name: "Before you connect" })).toBeVisible();

    await page.getByRole("button", { name: "I agree, continue" }).click();
    await expect(page.getByRole("heading", { name: "Connect your Spotify account" })).toBeVisible();
  });
});

// I.22: today's searches and units stay in view from the first screen to the
// last, also under the open options panel, and follow whoever spends them.
test.describe("today's quota", () => {
  test.use({ scenario: "noconfig" });

  test("is in view on every screen", async ({ page, app }) => {
    const quota = page.getByRole("region", { name: "Used today on YouTube" });
    const shows = async (searches: number, units: RegExp, heading: string) => {
      await expect(page.getByRole("heading", { name: heading })).toBeVisible();
      await expect(quota).toBeInViewport({ ratio: 1 });
      await expect(quota.getByRole("meter", { name: "Searches" })).toHaveAttribute("value", String(searches));
      await expect(quota).toContainText(`${searches} of 100`);
      await expect(quota).toContainText(units);
    };
    await english(page);
    await shows(0, /0 of 10,000/, "Set up your Spotify and Google apps");
    await expect(quota).toContainText(/Resets at \d+:\d{2} [AP]M/);
    await page.getByLabel("Spotify Client ID").fill(spotifyID);
    await page.getByLabel("Google Client ID").fill(googleID);
    await page.getByLabel("Google client secret", { exact: true }).fill(googleSecret);
    await page.getByRole("button", { name: "Save and continue" }).click();
    await shows(0, /0 of 10,000/, "Before you connect");
    await page.getByRole("button", { name: "I agree, continue" }).click();

    await spentToday(app, 1665, 57); // the command line, meanwhile
    await expect(quota).toContainText("57 of 100", { timeout: 10_000 });
    await shows(57, /1,665 of 10,000/, "Connect your Spotify account");
    await page.getByRole("button", { name: "Connect Spotify" }).click();
    await page.getByRole("checkbox", { name: /Covers/ }).check();
    await shows(57, /1,665 of 10,000/, "Choose the playlists to copy");

    await page.getByRole("button", { name: "Options" }).click();
    const panel = (await page.getByRole("complementary", { name: "Options" }).boundingBox())!;
    expect(panel.y + panel.height).toBeLessThanOrEqual((await quota.boundingBox())!.y);
    await page.keyboard.press("Escape");

    await page.getByRole("button", { name: "Continue" }).click();
    await shows(57, /1,665 of 10,000/, "Connect your YouTube channel");
    await page.getByRole("button", { name: "Connect YouTube" }).click();
    await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
    await expect(page.getByRole("button", { name: "Write to YouTube" })).toBeVisible();
    await shows(59, /1,6\d{2} of 10,000/, "Review what will change on YouTube"); // two songs
    await page.getByRole("button", { name: "Write to YouTube" }).click();
    await shows(59, /1,7\d{2} of 10,000/, "Your playlists are on YouTube"); // two videos, 50 units each
  });
});

// Review of round 4: focus moves only when the focused control disappears.
// Clicking empty space and coming back from the editor must not scroll the
// page back up to the heading.
test.describe("focus on the setup screen", () => {
  test.use({ scenario: "noconfig", viewport: { width: 900, height: 480 } });

  test("a click on empty space keeps the scroll position", async ({ page }) => {
    await english(page);
    await byHand(page);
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

test.describe("a login nobody finishes", () => {
  // The browser logs the refused calls, and Wails reports the backend's answer
  // to a cancelled one as an unhandled rejection, by design (cancellable.js).
  // One pattern: Playwright reads an array of two as [value, options].
  test.use({ scenario: "waiting", ignoreErrors: [/status of (422|500)|Unhandled rejection in cancelled promise.*context canceled/] });

  test("offers the page and its link, and can be cancelled", async ({ page, app }) => {
    // The clipboard belongs to whoever runs the tests: answer for it.
    let clipboardWorks = false;
    const copied: string[] = [];
    await page.route("**/wails/runtime", async (route) => {
      const call = route.request().postDataJSON() as { object: number; args?: { text?: string } };
      if (call.object !== 1) return route.fallback(); // 1: Wails' clipboard
      copied.push(call.args?.text ?? "");
      return clipboardWorks ? route.fulfill({ json: true }) : route.fulfill({ status: 500, body: "no clipboard" });
    });
    await english(page);

    const connect = page.getByRole("button", { name: "Connect Spotify" });
    await connect.click();
    await expect(page.getByText("Waiting for you to log in in your browser")).toBeVisible();
    await page.getByRole("link", { name: "Open the login page" }).click();
    const url = "https://accounts.spotify.com/authorize?client_id=e2e";
    await expect.poll(async () => (await app.state()).opened).toEqual([url, url]); // by itself, and by hand

    await page.getByRole("button", { name: "Copy link" }).click();
    await expect(page.getByRole("alert")).toBeVisible();
    await page.getByRole("button", { name: "Cancel" }).click();
    await expect(connect).toBeEnabled();
    await expect(page.getByRole("alert")).toHaveCount(0); // cancelling is not an error

    clipboardWorks = true;
    await connect.click();
    await page.getByRole("button", { name: "Copy link" }).click();
    await expect(page.getByRole("button", { name: "Copied" })).toBeVisible();
    expect(copied).toEqual([url, url]);
    await page.getByRole("button", { name: "Cancel" }).click();
    await expect(connect).toBeEnabled();
  });
});
