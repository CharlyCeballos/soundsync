import { test, expect, english, language, chooseAndReview, spentToday } from "./fixtures";

test.describe("same-title playlist (todo 4.4)", () => {
  test.use({ scenario: "samename" });

  test("uses the user's playlist after asking", async ({ page, app }) => {
    await english(page);
    await chooseAndReview(page, ["Covers"]);
    await expect(page.getByText("Which one should it use?")).toBeVisible();
    const find = page.getByRole("button", { name: "Find the songs on YouTube" });
    await expect(find).toBeDisabled();

    await page.getByRole("radio", { name: /Use “Covers”/ }).check();
    await find.click();
    await expect(page.getByText("Use “Covers” and add Soundsync's line to its description")).toBeVisible();
    await page.getByRole("button", { name: "Write to YouTube" }).click();
    await expect(page.getByRole("heading", { name: "Your playlists are on YouTube" })).toBeVisible();
    // Adopting combines: its own video stays this time, and the app says so.
    await expect(page.getByText("Its other videos were kept")).toBeVisible();
    const { counts } = await app.state();
    expect(counts.Updates).toBe(1);
    expect(counts.Inserts).toBe(0);
  });

  test("creates a new playlist when the user says so", async ({ page, app }) => {
    await english(page);
    await chooseAndReview(page, ["Covers"]);
    await page.getByRole("radio", { name: "Create a new playlist" }).check();
    await page.getByLabel("New playlists will be").selectOption("unlisted");
    await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
    await expect(page.getByText("Create “Covers” (unlisted)")).toBeVisible();
    await page.getByRole("button", { name: "Write to YouTube" }).click();
    await expect(page.getByText("Up to date")).toBeVisible();
    expect((await app.state()).counts.Inserts).toBe(1);
  });
});

test.describe("a video twice in the playlist (todo R.21)", () => {
  test.use({ scenario: "repeats" });

  test("shows the repeat apart and removes it after the user confirms", async ({ page, app }) => {
    await english(page);
    await chooseAndReview(page, ["Covers"]);
    await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
    await expect(page.getByText("Repeated copy: will be removed")).toBeVisible();
    await expect(page.getByText("Remove 1 video")).toBeVisible();
    expect((await app.state()).counts.Deletes).toBe(0); // nothing goes before the yes
    await page.getByRole("button", { name: "Write to YouTube" }).click();
    await expect(page.getByRole("heading", { name: "Your playlists are on YouTube" })).toBeVisible();
    expect((await app.state()).counts.Deletes).toBe(1);
  });
});

test.describe("failures that are not the quota (todo R.24)", () => {
  test.describe("a refused video", () => {
    test.use({ scenario: "refused" });

    test("skips it, adds the rest and says which one", async ({ page, app }) => {
      await english(page);
      await chooseAndReview(page, ["The Way to My Favorite Part"]);
      await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
      await page.getByRole("button", { name: "Write to YouTube" }).click();
      await expect(page.getByRole("heading", { name: "Your playlists are on YouTube" })).toBeVisible();
      await expect(page.getByText("YouTube refused this video")).toBeVisible();
      await expect(page.getByText("Added", { exact: true }).first()).toBeVisible();
      expect((await app.state()).counts.ItemInserts).toBe(2); // tried both, one refused
    });
  });

  test.describe("a search that keeps failing", () => {
    test.use({ scenario: "searchfail" });

    test("writes what was found; the rest waits", async ({ page, app }) => {
      await english(page);
      await chooseAndReview(page, ["The Way to My Favorite Part"]);
      await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
      await expect(page.getByText("A search kept failing on YouTube's side")).toBeVisible();
      await expect(page.getByText("backendError")).toHaveCount(0); // no raw API text
      await expect(page.getByText("1 song waits for the next search.")).toBeVisible();
      await expect(page.getByText("Today's searches are used up")).toHaveCount(0); // they are not
      await page.getByRole("button", { name: "Write to YouTube" }).click();
      await expect(page.getByRole("heading", { name: "Your playlists are on YouTube" })).toBeVisible();
      const { counts } = await app.state();
      expect(counts.ItemInserts).toBe(1); // the song found before the failure
      expect(counts.Searches).toBe(4); // one fine, then one sent three times: no search repeated
    });
  });
});

test.describe("a collaborative playlist (todo T.7)", () => {
  test.use({ scenario: "collab" });

  test("a friend's playlist the user edits is copied to the user's own channel", async ({ page, app }) => {
    await english(page);
    await page.getByRole("button", { name: "Connect Spotify" }).click();
    await expect(page.getByText("Collaborative")).toBeVisible();
    await page.getByRole("checkbox", { name: /Road Trip/ }).check();
    await page.getByRole("button", { name: "Continue" }).click();
    await page.getByRole("button", { name: "Connect YouTube" }).click();
    await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
    await expect(page.getByText("Create “Road Trip” (private)")).toBeVisible();
    await page.getByRole("button", { name: "Write to YouTube" }).click();
    await expect(page.getByRole("heading", { name: "Your playlists are on YouTube" })).toBeVisible();
    const { counts } = await app.state();
    expect(counts.Inserts).toBe(1);
    expect(counts.ItemInserts).toBe(2);
  });
});

test.describe("a large library", () => {
  test.use({ scenario: "many" });

  test("shows 20 playlists per page and filters by name", async ({ page }) => {
    await english(page);
    await page.getByRole("button", { name: "Connect Spotify" }).click();
    await expect(page.getByText("1–20 of 25")).toBeVisible();
    await expect(page.getByRole("checkbox")).toHaveCount(20);
    await page.getByRole("button", { name: "Next page" }).click();
    await expect(page.getByText("21–25 of 25")).toBeVisible();
    await expect(page.getByRole("checkbox")).toHaveCount(5);

    await page.getByLabel("Filter playlists").fill("Mix 2");
    await expect(page.getByRole("checkbox")).toHaveCount(3); // Mix 20, 21, 22
    await page.getByLabel("Filter playlists").fill("nothing like this");
    await expect(page.getByText("No playlist matches")).toBeVisible();
    await page.getByRole("button", { name: "Clear filter" }).click();
    await expect(page.getByText("1–20 of 25")).toBeVisible();
  });
});

// The quota is the day's, not the session's: what was spent before the app
// opened is gone too.
test("counts the searches spent earlier today", async ({ page, app }) => {
  await spentToday(app, 5000, 99);
  await english(page);
  await chooseAndReview(page, ["Covers"]);
  await expect(page.getByText("1 of 100 is left today")).toBeVisible();
  await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
  await expect(page.getByText("Today's searches are used up.")).toBeVisible();
  await expect(page.getByText("1 song waits for the next search.")).toBeVisible();
  await page.getByRole("button", { name: "Write to YouTube" }).click();
  await expect(page.getByRole("heading", { name: "Your playlists are on YouTube" })).toBeVisible();
  await expect(page.getByRole("region", { name: "Used today on YouTube" })).toContainText(/100 of 100.*5,\d{3} of 10,000/);

  // Nothing left for the song that waited: it is not up to date, and says so.
  await page.getByRole("button", { name: "Copy more playlists" }).click();
  await page.getByRole("checkbox", { name: /Covers/ }).check();
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByText("new songs wait until then")).toBeVisible();
  await page.getByRole("button", { name: "Find the songs on YouTube" }).click();
  await expect(page.getByText("Nothing to write for now.")).toBeVisible();
  await expect(page.getByText("1 song waits for the next search.")).toBeVisible();
  await expect(page.getByText(/up to date/i)).toHaveCount(0);
  expect((await app.state()).counts.Searches).toBe(1);
});

test.describe("daily quota", () => {
  test.use({ scenario: "quota" });

  test("stops cleanly and says why, in Spanish", async ({ page }) => {
    await language(page, "Español");
    await page.getByRole("button", { name: "Conectar Spotify" }).click();
    await page.getByRole("checkbox", { name: /Covers/ }).check();
    await page.getByRole("button", { name: "Continuar" }).click();
    await page.getByRole("button", { name: "Conectar YouTube" }).click();
    await page.getByRole("button", { name: "Buscar las canciones en YouTube" }).click();
    await page.getByRole("button", { name: "Escribir en YouTube" }).click();
    await expect(page.getByRole("heading", { name: "La copia se detuvo" })).toBeVisible();
    await expect(page.getByText("Se agotó la quota diaria de YouTube")).toHaveCount(1); // said once, not per playlist
    await expect(page.getByText("Detenida")).toBeVisible();
    // Soundsync counted less, but YouTube has the last word (todo I.22).
    await expect(page.getByRole("region", { name: "Gasto de hoy en YouTube" })).toContainText("10,000 de 10,000");
  });
});
