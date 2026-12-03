import { execFileSync } from "node:child_process";

import { expect, test, type Browser, type Page } from "@playwright/test";

const signupCode = "smoke-test-sign-up-code";

// Gives the page a passkey authenticator, as Chrome's DevTools can: a real WebAuthn authenticator in software, which
// says yes to Face ID or a fingerprint on its own.
async function addAuthenticator(page: Page) {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("WebAuthn.enable");
  await cdp.send("WebAuthn.addVirtualAuthenticator", {
    options: {
      protocol: "ctap2",
      transport: "internal",
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  });
}

// Makes a new account with a passkey and leaves the page signed in, on the library. Returns the username.
async function signUp(page: Page): Promise<string> {
  const name = `smoke-${Date.now()}-${Math.floor(Math.random() * 1e6)}`.slice(0, 32);
  await addAuthenticator(page);
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Welcome to Utanabi" })).toBeVisible();
  await page.getByLabel("Choose a username").fill(name);
  await page.getByLabel("Invite code").fill(signupCode);
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByRole("button", { name: "Save passkey" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText(libraryHeading());
  return name;
}

// Your reading settings, in the song view: the phone player's Reading button opens its sheet; the desktop has the
// Japanese and English choices in its toolbar, always there, and romaji in its View menu.
async function openReading(page: Page) {
  if (desktop()) {
    return;
  }
  await page
    .getByRole("region", { name: "Player" })
    .getByRole("button", { name: /^Reading/ })
    .click();
  await expect(page.getByRole("dialog", { name: "Reading" })).toBeVisible();
}

async function closeReading(page: Page) {
  if (desktop()) {
    return;
  }
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
}

// One of the song's less used actions: in the phone's More sheet, or the desktop toolbar's More menu.
async function songAction(page: Page, name: string) {
  if (desktop()) {
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name }).click();
    return;
  }
  await page.getByRole("button", { name: /^More/ }).click();
  await expect(page.getByRole("dialog", { name: "More" })).toBeVisible();
  await page.getByRole("button", { name: name.replace(/…$/, ""), exact: true }).click();
}

// Deleting a song happens at once, back on the library, with Undo in a toast.
async function deleteSong(page: Page) {
  await songAction(page, "Delete song");
  await expect(page.getByText(/^Deleted /)).toBeVisible();
}

// Back from a song to the library: the phone's back button, or the desktop breadcrumb's Songs.
async function leaveSong(page: Page) {
  if (desktop()) {
    await page.getByRole("navigation", { name: "Breadcrumb" }).getByRole("link", { name: "Songs" }).click();
  } else {
    await page.getByRole("link", { name: "Back to your songs" }).click();
  }
}

// Each test runs in the phone project and the desktop project (playwright.config.ts). Where the two interfaces do the
// same thing differently, these helpers take the way that interface does it.
function desktop(): boolean {
  return test.info().project.name === "desktop";
}

// The library's place in the Main navigation: the phone tab bar's Library, or the desktop sidebar's Songs (under
// Library, with its count).
function libraryName(): { name: string | RegExp; exact?: boolean } {
  return desktop() ? { name: /^Songs\b/ } : { name: "Library", exact: true };
}

// The library's title: Library on the phone, Songs, the sidebar's place, on the desktop.
function libraryHeading(): string {
  return desktop() ? "Songs" : "Library";
}

// A song in the library: a row of the desktop's table, or a link in the phone's list (not the mini player's, which
// shows the song played last).
function librarySong(page: Page, title: string) {
  return desktop()
    ? page.getByRole("grid").getByRole("row", { name: new RegExp(title) })
    : page.getByRole("main").getByRole("link", { name: new RegExp(title) });
}

// Opens a song from the library: a double-click on the desktop's row, a tap on the phone's.
async function openFromLibrary(page: Page, title: string) {
  if (desktop()) {
    await librarySong(page, title).dblclick();
  } else {
    await librarySong(page, title).click();
  }
}

// Back to the library: the phone tab bar's Library, or the desktop sidebar's Songs.
async function toLibrary(page: Page) {
  await page.getByRole("navigation", { name: "Main" }).getByRole("link", libraryName()).click();
}

// To Settings: the phone tab bar's You, or the desktop sidebar's Settings.
async function toSettings(page: Page) {
  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: desktop() ? "Settings" : "You", exact: true })
    .click();
}

// The song search screen: the empty phone library's Find a song to add, or on the desktop the search palette's Search
// online, which the sidebar's search opens.
async function openSearch(page: Page) {
  if (desktop()) {
    await page.getByRole("navigation", { name: "Main" }).getByRole("button", { name: "Search or add songs" }).click();
    await page
      .getByRole("dialog", { name: "Search or add songs" })
      .getByRole("option", { name: "Search online" })
      .click();
  } else {
    await page.getByRole("link", { name: "Find a song to add" }).click();
  }
}

test("each project shows its own interface", async ({ page }) => {
  await signUp(page);
  await expect(page.locator("html")).toHaveAttribute("data-interface", desktop() ? "desktop" : "phone");
});

test("the phone's tab bar moves between Library, Learn, and You, and goes on a song", async ({ page }) => {
  test.skip(desktop(), "the tab bar is the phone's; the desktop has its sidebar");
  await signUp(page);
  const tabs = page.getByRole("navigation", { name: "Main" });
  const tab = (name: string) => tabs.getByRole("link", { name, exact: true });
  await expect(tab("Library")).toHaveAttribute("aria-current", "page");
  // Nothing has played, so there's no mini player.
  await expect(page.getByRole("complementary", { name: "Now playing" })).toHaveCount(0);
  // Study things are in Learn, never in the library.
  await expect(page.getByRole("link", { name: /Pinned/ })).toHaveCount(0);

  await tabs.getByRole("link", { name: /^Learn/ }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Learn");
  await expect(tab("Learn")).toHaveAttribute("aria-current", "page");
  // A new account has nothing studied, so nothing to review.
  await expect(page.getByRole("heading", { name: "Your words" })).toBeVisible();
  await expect(page.getByText("Nothing to review now")).toBeVisible();
  await page.getByRole("link", { name: /Pinned lines/ }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Pinned lines");
  await expect(tab("Learn")).toHaveAttribute("aria-current", "page");
  await page.getByRole("link", { name: "Back to Learn" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Learn");

  await tab("You").click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Settings");
  await expect(tab("You")).toHaveAttribute("aria-current", "page");

  // The song view is full screen, with its own player.
  await page.goto("/#/song/1");
  await expect(tabs).toHaveCount(0);
  await page.goto("/#/");
  await expect(tab("Library")).toBeVisible();
});

test("the daily goal is set in Settings, kept on the server, and Learn counts today against it", async ({ page }) => {
  await signUp(page);
  await toSettings(page);
  const goal = page.getByRole("radiogroup", { name: "Daily goal, in cards" });
  await expect(goal.getByRole("radio", { name: "30", exact: true })).toHaveAttribute("aria-checked", "true");
  await goal.getByRole("radio", { name: "20", exact: true }).click();
  await expect(goal.getByRole("radio", { name: "20", exact: true })).toHaveAttribute("aria-checked", "true");

  await page.reload();
  await expect(
    page.getByRole("radiogroup", { name: "Daily goal, in cards" }).getByRole("radio", { name: "20", exact: true }),
  ).toHaveAttribute("aria-checked", "true");

  await page.goto("/#/learn");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(desktop() ? "Today" : "Learn");
  await expect(page.getByText("Answer 20 cards today to start a streak")).toBeVisible();
});

test("health returns 200", async ({ request }) => {
  const res = await request.get("/health");
  expect(res.status()).toBe(200);
});

test("the app's script comes gzipped for a browser that takes it", async ({ request }) => {
  const page = await (await request.get("/")).text();
  const script = /\/assets\/[^"]+\.js/.exec(page)?.[0];
  expect(script).toBeTruthy();
  const zipped = await request.get(script ?? "", { headers: { "Accept-Encoding": "gzip" } });
  expect(zipped.headers()["content-encoding"]).toBe("gzip");
  expect(zipped.headers()["vary"]).toContain("Accept-Encoding");
  const plain = await request.get(script ?? "", { headers: { "Accept-Encoding": "identity" } });
  expect(plain.headers()["content-encoding"]).toBeUndefined();
  expect((await zipped.body()).equals(await plain.body())).toBe(true);
});

test("the UI loads and the bound method answers", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);

  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toContainText(libraryHeading());
  await toSettings(page);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Settings");
  await page.getByRole("link", { name: /About Utanabi/ }).click();
  await expect(page.getByTestId("about")).toContainText("server");
  expect(errors).toEqual([]);
});

test("a chosen mode and palette override the defaults and are remembered", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await signUp(page);
  await page.goto("/#/settings");
  const root = page.locator("html");
  const background = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  await expect(page.getByRole("radio", { name: "Auto" })).toBeChecked();
  const dark = await background();

  await page.getByRole("radio", { name: "Light" }).check();
  await expect(root).toHaveAttribute("data-theme", "light");
  expect(await background()).not.toBe(dark);

  await page.reload();
  await expect(root).toHaveAttribute("data-theme", "light");
  await expect(page.getByRole("radio", { name: "Light" })).toBeChecked();

  await page.getByRole("radio", { name: "Auto" }).check();
  await expect(root).not.toHaveAttribute("data-theme");
  expect(await background()).toBe(dark);

  // A palette changes the colours in either mode, and is remembered too.
  await page.getByRole("radio", { name: "Nord" }).check();
  await expect(root).toHaveAttribute("data-palette", "nord");
  expect(await background()).toBe("rgb(46, 52, 64)");
  await page.reload();
  await expect(page.getByRole("radio", { name: "Nord" })).toBeChecked();
  expect(await background()).toBe("rgb(46, 52, 64)");
  await page.getByRole("radio", { name: "Utanabi" }).check();
  await expect(root).not.toHaveAttribute("data-palette");
  expect(await background()).toBe(dark);

  // Your reading settings are here too, the same as in the song view, and saved for your account. Romaji is a
  // switch, off for a new account, with its style once it's on.
  const romaji = page.getByRole("switch", { name: "Romaji" });
  const toukyou = page.getByRole("radiogroup", { name: "Romaji style" }).getByRole("radio", { name: "Toukyou" });
  await expect(romaji).toHaveAttribute("aria-checked", "false");
  await expect(
    page.getByRole("radiogroup", { name: "Japanese" }).getByRole("radio", { name: "Furigana" }),
  ).toBeChecked();
  await romaji.click();
  await toukyou.click();
  await expect(toukyou).toBeChecked();
  // Wait for the save, then read it back from the server, not the page's copy.
  await page.waitForLoadState("networkidle");
  await page.evaluate(() => window.localStorage.clear());
  await page.reload();
  await expect(romaji).toHaveAttribute("aria-checked", "true");
  await expect(toukyou).toBeChecked();
});

test("a song with your own lyrics can be added, read, and deleted", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  // The smoke data folder survives between runs, so each run uses its own title.
  const title = `星の歌 ${Date.now()}`;

  await page.goto("/");
  await page.goto("/#/add");

  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByText("title is required")).toBeVisible();

  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Artist").fill("Demo Artist");
  await page.getByLabel("Lyrics").fill("夜の空に\n星が光る\n\n君の声を探している");
  await page.getByRole("button", { name: "Save song" }).click();

  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  // The current line is a group of word buttons; the other lines are buttons that make a line current.
  await expect(page.getByRole("group", { name: "夜の空に" })).toHaveAttribute("aria-current", "true");
  await page.getByRole("button", { name: "星が光る" }).click();
  await expect(page.getByRole("group", { name: "星が光る" })).toHaveAttribute("aria-current", "true");

  const night = page.getByRole("button", { name: "夜の空に" });
  await expect(night.locator("ruby").first()).toBeVisible();
  await expect(night.locator("rt").first()).toHaveText("よる");
  await openReading(page);
  // Romaji: a switch in the phone's Reading sheet, a check in the desktop's View menu, never on the song's own
  // controls there.
  const view = page.getByRole("button", { name: "View", exact: true });
  const romaji = desktop()
    ? page.getByRole("menuitemcheckbox", { name: "Romaji", exact: true })
    : page.getByRole("switch", { name: "Romaji" });
  const macrons = desktop()
    ? page.getByRole("menuitemcheckbox", { name: "Romaji as Tōkyō" })
    : page.getByRole("radiogroup", { name: "Romaji style" }).getByRole("radio", { name: "Tōkyō" });
  // How the Japanese is written is one choice of three: furigana, kanji only, or kana only.
  const reading = page.getByRole("radiogroup", { name: "Japanese" });
  const kanji = reading.getByRole("radio", { name: /^Kanji( only)?$/ });
  const furigana = reading.getByRole("radio", { name: "Furigana" });
  if (desktop()) {
    await view.click();
  }
  await expect(romaji).toHaveAttribute("aria-checked", "false");
  await expect(furigana).toBeChecked();
  await romaji.click();
  await kanji.click();
  await expect(kanji).toBeChecked();
  await closeReading(page);
  if (!desktop()) {
    // The phone's Reading button says what's on.
    await expect(
      page.getByRole("region", { name: "Player" }).getByRole("button", { name: "Reading: Kanji only, Romaji" }),
    ).toBeVisible();
  }
  await expect(night.getByText("yoru no sora ni")).toBeVisible();
  await expect(night.locator("rt")).toHaveCount(0);
  await expect(night).toContainText("夜の空に");

  await page.reload();
  await openReading(page);
  if (desktop()) {
    await view.click();
    await expect(macrons).toHaveAttribute("aria-checked", "true");
    await page.keyboard.press("Escape");
  } else {
    await expect(macrons).toBeChecked();
  }
  await expect(kanji).toBeChecked();
  await furigana.click();
  await expect(furigana).toBeChecked();
  await closeReading(page);
  // After a reload the first line is current again.
  await expect(page.getByRole("group", { name: "夜の空に" }).locator("rt").first()).toHaveText("よる");

  await leaveSong(page);
  await expect(librarySong(page, title)).toBeVisible();

  await openFromLibrary(page, title);
  await deleteSong(page);
  await expect(librarySong(page, title)).toHaveCount(0);
  // Undo brings it back, and opens it again.
  await page.getByRole("button", { name: "Undo" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  await deleteSong(page);
  await expect(librarySong(page, title)).toHaveCount(0);

  expect(errors).toEqual([]);
});

test("pinning a line from the song adds it to Learn, with Undo", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `ピンの歌 ${Date.now()}`;

  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に\n星が光る");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  await expect(page.getByRole("group", { name: "夜の空に" })).toHaveAttribute("aria-current", "true");

  // Pin line, in the player: the phone's, or the desktop's bar along the bottom (or P there).
  const pin = page.getByRole("button", { name: "Pin line" });
  // The desktop's says Pinned once it is; the phone's is an icon whose name stays, pressed once it's pinned.
  const pinned = desktop() ? page.getByRole("button", { name: "Pinned" }) : pin;
  const undo = page.getByRole("button", { name: "Undo" });
  await pin.click();
  await expect(page.getByText("Line pinned to Learn")).toBeVisible();
  await expect(pinned).toHaveAttribute("aria-pressed", "true");
  // Undo takes the pin away again.
  await undo.click();
  await expect(pin).toHaveAttribute("aria-pressed", "false");

  if (desktop()) {
    await page.locator("body").press("p");
  } else {
    await pin.click();
  }
  await expect(pinned).toHaveAttribute("aria-pressed", "true");
  // Unpinning offers Undo too, which pins it back.
  await pinned.click();
  await expect(page.getByText("Unpinned")).toBeVisible();
  await expect(pin).toHaveAttribute("aria-pressed", "false");
  await undo.click();
  await expect(pinned).toHaveAttribute("aria-pressed", "true");

  if (desktop()) {
    // A line's right-click menu pins it too, without moving to it.
    await page.getByRole("button", { name: "星が光る" }).click({ button: "right" });
    await page.getByRole("menuitem", { name: "Pin line" }).click();
    await expect(page.getByText("Line pinned to Learn")).toBeVisible();
    await expect(page.getByRole("group", { name: "夜の空に" })).toHaveAttribute("aria-current", "true");
  }

  // Both are in Learn's Pinned lines, under the song.
  await page.goto("/#/pinned");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Pinned lines");
  await expect(page.getByRole("main").getByRole("link", { name: title })).toBeVisible();
  // Each a button, named by the line with its furigana.
  await expect(page.getByRole("button", { name: /^夜 よる の 空 そら に/ })).toBeVisible();
  await expect(page.getByRole("button", { name: /^星 ほし が 光 ひか る/ })).toHaveCount(desktop() ? 1 : 0);

  expect(errors).toEqual([]);
});

test("today's review starts from Learn with what's due, a pinned line here", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `今日の歌 ${Date.now()}`;
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に\n星が光る");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  await page.getByRole("button", { name: "Pin line" }).click();
  await expect(page.getByText("Line pinned to Learn")).toBeVisible();

  // A line pinned and never practised is due, so Learn offers today's review: Start review on the desktop (or
  // Enter), and at the foot of the phone's Learn tab with how many cards.
  await page.goto("/#/learn");
  if (desktop()) {
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Today");
    await expect(page.getByText("From your pinned lines.")).toBeVisible();
    await expect(page.getByRole("link", { name: "Start review" })).toBeVisible();
    await page.locator("body").press("Enter");
  } else {
    await page.getByRole("link", { name: "Start today's review · 1 card" }).click();
  }
  // With no word due, the review is the pinned lines' practice.
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Practice");
  await page.getByRole("button", { name: "Show the meaning" }).click();
  await page.getByRole("button", { name: "I knew it" }).click();
  // One right answer isn't learned yet, so the line comes round again.
  await expect(page.getByRole("button", { name: "Show the meaning" })).toBeVisible();

  expect(errors).toEqual([]);
});

test("a song goes into a new playlist, which lists it, and the playlist deletes with Undo", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `夜の歌 ${Date.now()}`;
  const name = `Drive ${Date.now()}`;

  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に\n星が光る");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  await songAction(page, "Add to playlist…");
  const picker = page.getByRole("dialog", { name: /to a playlist/ });
  await picker.getByRole("button", { name: "New playlist" }).click();
  await picker.getByLabel("New playlist's name").fill(name);
  await picker.getByRole("button", { name: "Make", exact: true }).click();
  await expect(page.getByText(`Made ${name} with ${title}`)).toBeVisible();

  // Your playlists: the phone Library's Playlists segment, or the desktop's All playlists (the song view's sidebar is a
  // rail, without each playlist).
  await page.goto("/#/playlists");
  await page.getByRole("link", { name: new RegExp(`^${name}`) }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(name);
  if (desktop()) {
    await expect(librarySong(page, title)).toBeVisible();
    await page.getByRole("button", { name: "Playlist", exact: true }).click();
    await page.getByRole("menuitem", { name: "Delete playlist" }).click();
  } else {
    await expect(page.getByRole("main").getByRole("link", { name: new RegExp(`^${title}`) })).toBeVisible();
    await page.getByRole("button", { name: "Playlist actions" }).click();
    await page.getByRole("button", { name: "Delete playlist" }).click();
  }
  await expect(page.getByText(`Deleted ${name}`)).toBeVisible();
  await page.getByRole("button", { name: "Undo" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(name);

  expect(errors).toEqual([]);
});

// The smoke server has no dictionary.db, so particles are explained from the built-in grammar list and content words
// say their meanings aren't installed.
test("words show each word's English under it and open a sheet when tapped", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `言葉の歌 ${Date.now()}`;

  await page.goto("/");
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に星が光る\n君の声を探している");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  const english = page.getByRole("radiogroup", { name: "English" });
  await expect(page.getByText("(subject)")).toHaveCount(0);
  await openReading(page);
  await expect(english.getByRole("radio", { name: "Off" })).toBeChecked();
  await english.getByRole("radio", { name: /^Word(s| by word)$/ }).click();
  await expect(english.getByRole("radio", { name: /^Word(s| by word)$/ })).toBeChecked();
  await closeReading(page);

  // Each word's English sits under that word: the particle が carries "(subject)", and を "(object)" in the next line.
  const line = page.getByRole("group", { name: "夜の空に星が光る" });
  await expect(line.getByRole("button", { name: "が, (subject)" })).toBeVisible();
  await expect(line.getByRole("button", { name: "の, 's" })).toBeVisible();
  await expect(page.getByRole("button", { name: "君の声を探している" }).getByText("(object)")).toBeVisible();

  await line.getByRole("button", { name: "星", exact: true }).click();
  if (desktop()) {
    // The desktop shows the word in its word pane, beside the lyrics, and marks it; ← and → move between words.
    const pane = page.getByRole("region", { name: /星/ });
    await expect(pane.getByRole("heading", { level: 2 })).toContainText("星");
    await expect(pane.getByText("Meanings aren't installed")).toBeVisible();
    await expect(line.getByRole("button", { name: "星", exact: true })).toHaveAttribute("aria-current", "true");
    await page.keyboard.press("ArrowRight");
    await expect(page.getByRole("region", { name: /が/ }).getByText("Subject marker")).toBeVisible();
    await expect(line.getByRole("button", { name: "が, (subject)" })).toHaveAttribute("aria-current", "true");
    await page.keyboard.press("ArrowLeft");
    await expect(pane.getByRole("heading", { level: 2 })).toContainText("星");

    await page.getByRole("button", { name: "君の声を探している" }).click();
    const searching = page.getByRole("group", { name: "君の声を探している" });
    await searching.getByRole("button", { name: "探している" }).click();
    await expect(page.getByText("探す, in the 〜ている form")).toBeVisible();
    await expect(page.getByText("Ongoing action or state")).toBeVisible();
  } else {
    const sheet = page.getByRole("dialog");
    await expect(sheet).toBeVisible();
    await expect(sheet.getByRole("heading", { level: 2 })).toContainText("星");
    await expect(sheet.getByText("Meanings aren't installed")).toBeVisible();
    // The sheet takes focus itself, so its buttons aren't ringed on a tap; Tab reaches them.
    await expect(sheet).toBeFocused();
    // The header's buttons come in the order they're shown: Edit, then Close.
    await page.keyboard.press("Tab");
    await expect(sheet.getByRole("button", { name: "Edit this word" })).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(sheet.getByRole("button", { name: "Close" })).toBeFocused();
    await sheet.getByRole("button", { name: "Close" }).click();
    await expect(sheet).toHaveCount(0);

    await line.getByRole("button", { name: "が, (subject)" }).click();
    await expect(sheet.getByText("Subject marker")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(sheet).toHaveCount(0);

    await page.getByRole("button", { name: "君の声を探している" }).click();
    const searching = page.getByRole("group", { name: "君の声を探している" });
    await searching.getByRole("button", { name: "探している" }).click();
    await expect(sheet.getByText("探す, in the 〜ている form")).toBeVisible();
    await expect(sheet.getByText("Ongoing action or state")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(sheet).toHaveCount(0);
  }

  await page.reload();
  await openReading(page);
  await expect(english.getByRole("radio", { name: /^Word(s| by word)$/ })).toBeChecked();
  await english.getByRole("radio", { name: "Off" }).click();
  await closeReading(page);

  await leaveSong(page);
  await toSettings(page);
  await page.getByRole("link", { name: /About Utanabi/ }).click();
  await expect(page.getByText(/Electronic Dictionary Research and Development Group/)).toBeVisible();
  if (desktop()) {
    await page.getByRole("navigation", { name: "Breadcrumb" }).getByRole("link", { name: "Settings" }).click();
  } else {
    await page.getByRole("link", { name: "Back to settings" }).click();
  }
  await toLibrary(page);
  await openFromLibrary(page, title);
  await deleteSong(page);
  await expect(librarySong(page, title)).toHaveCount(0);

  expect(errors).toEqual([]);
});

// Searching sends the query to LRCLIB, so CI checks only the parts that don't touch the network.
test("the search screen opens and asks for a query before searching", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);

  await page.goto("/");
  await openSearch(page);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Find a song");
  await expect(page.getByRole("searchbox")).toBeFocused();
  // The stand-in field that holds the phone's keyboard up during the tap is gone once the search field has focus.
  await expect(page.locator("[data-keyboard-hold]")).toHaveCount(0);

  await page.getByRole("button", { name: "Search", exact: true }).click();
  await expect(page.getByText("query is required")).toBeVisible();

  await page.getByRole("link", { name: "Back to your songs" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText(libraryHeading());

  // A search in the address runs on arrival: the share-sheet shortcut opens song search with a shared link.
  await page.goto("/#/search?q=https%3A%2F%2Fexample.com%2Fsong");
  await expect(page.getByRole("searchbox")).toHaveValue("https://example.com/song");
  await page.goto("/?share=https%3A%2F%2Fexample.com%2Fshared");
  await expect(page.getByRole("searchbox")).toHaveValue("https://example.com/shared");
  expect(new URL(page.url()).search).toBe("");
  expect(errors).toEqual([]);
});

test("the phone library's search, in thumb reach, opens search with your recent songs and searches", async ({
  page,
}) => {
  test.skip(desktop(), "the bottom search field is the phone's; the desktop has its search palette");
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `Filter test ${Date.now()}`;
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に星が光る");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  await page.goto("/");
  // The search field sits just above the tab bar, in thumb reach.
  const bottom = page.getByRole("link", { name: "Search songs, or paste a link" });
  const fieldBox = await bottom.boundingBox();
  const tabsBox = await page.getByRole("navigation", { name: "Main" }).boundingBox();
  expect(fieldBox?.y ?? 0).toBeGreaterThan(600);
  expect((fieldBox?.y ?? 0) + (fieldBox?.height ?? 0)).toBeLessThanOrEqual(tabsBox?.y ?? 0);
  await bottom.click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Find a song");
  const field = page.getByRole("searchbox");
  await expect(field).toBeFocused();
  // The song just opened is among the recent songs, before anything's typed.
  const recentSongs = page.getByRole("region", { name: "Recent songs" });
  await expect(recentSongs.getByRole("link", { name: new RegExp(title) })).toBeVisible();

  // As you type, your own songs that match.
  await field.fill("nothing like it");
  await expect(page.getByText("None of your songs match")).toBeVisible();
  await field.fill("filter TEST");
  const yours = page.getByRole("region", { name: "Your songs" });
  await yours.getByRole("link", { name: new RegExp(title) }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  // What you searched is kept, and can be cleared, with Undo.
  await page.goto("/");
  await page.getByRole("link", { name: "Search songs, or paste a link" }).click();
  const recentSearches = page.getByRole("region", { name: "Recent searches" });
  await expect(recentSearches.getByRole("button", { name: "filter TEST" })).toBeVisible();
  await page.getByRole("button", { name: "Clear recent searches" }).click();
  await expect(recentSearches).toHaveCount(0);
  await expect(page.getByText("Recent searches cleared")).toBeVisible();
  await page.reload();
  await expect(page.getByRole("region", { name: "Recent songs" })).toBeVisible();
  await expect(page.getByRole("region", { name: "Recent searches" })).toHaveCount(0);

  // Adding your own lyrics is search's fallback, at its foot, for a song that can't be found.
  await page.getByRole("link", { name: /Add your own lyrics/ }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Add your own lyrics");
  expect(errors).toEqual([]);
});

test("Ctrl or Cmd+K opens the search palette, which finds your songs and keeps your recent ones", async ({ page }) => {
  test.skip(!desktop(), "the search palette is the desktop's; the phone's Library search opens the search screen");
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `パレット ${Date.now()}`;
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に星が光る");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  await toLibrary(page);
  await expect(page.getByRole("heading", { level: 1 })).toContainText(libraryHeading());

  // The desktop project's browser says it's Chrome on Windows, whatever it runs on, so Mod is Ctrl.
  const palette = page.getByRole("dialog", { name: "Search or add songs" });
  await page.keyboard.press("Control+K");
  await expect(palette).toBeVisible();
  const field = palette.getByRole("combobox");
  await expect(field).toBeFocused();
  await expect(
    palette.getByRole("group", { name: "Recent songs" }).getByRole("option", { name: new RegExp(title) }),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(palette).toHaveCount(0);

  // The sidebar's search opens it too, and Escape gives the focus back.
  const opener = page.getByRole("navigation", { name: "Main" }).getByRole("button", { name: "Search or add songs" });
  await opener.click();
  await expect(field).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(palette).toHaveCount(0);
  await expect(opener).toBeFocused();

  // Typing finds the song, first in the list, and Enter opens it.
  await page.keyboard.press("Control+K");
  await field.fill("パレット");
  const found = palette.getByRole("group", { name: "Your songs" }).getByRole("option", { name: new RegExp(title) });
  await expect(found).toHaveAttribute("aria-selected", "true");
  await expect(palette.getByRole("option", { name: "Search online for “パレット”" })).toBeVisible();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  await expect(palette).toHaveCount(0);

  // The search is kept: choosing it searches again; the arrow keys move; Clear forgets it.
  await page.keyboard.press("Control+K");
  const searches = palette.getByRole("group", { name: "Recent searches" });
  await expect(searches.getByRole("option", { name: "パレット", exact: true })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await page.keyboard.press("ArrowDown");
  await expect(searches.getByRole("option", { name: "Clear recent searches" })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await page.keyboard.press("Enter");
  await expect(searches).toHaveCount(0);
  await expect(field).toBeFocused();
  await page.keyboard.press("Escape");

  // Its last option, for a song that can't be found, is adding your own lyrics.
  await page.keyboard.press("Control+K");
  await palette.getByRole("option", { name: /Add your own lyrics/ }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Add your own lyrics");
  expect(errors).toEqual([]);
});

test("a heart on the song makes it a favourite, listed under Favourites", async ({ page }) => {
  await signUp(page);
  const title = `好きな歌 ${Date.now()}`;
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に星が光る");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  const heart = page.getByRole("button", { name: /^Favourite/ });
  await expect(heart).toHaveAttribute("aria-pressed", "false");
  if (desktop()) {
    await page.locator("body").press("f");
  } else {
    await heart.click();
  }
  await expect(heart).toHaveAttribute("aria-pressed", "true");

  await page.goto("/");
  if (desktop()) {
    await page
      .getByRole("navigation", { name: "Main" })
      .getByRole("link", { name: /^Favourites/ })
      .click();
    await expect(page.getByRole("heading", { level: 1 })).toContainText("Favourites");
  } else {
    await page.getByRole("radio", { name: "Favourites" }).click();
    await expect(page).toHaveURL(/#\/favourites$/);
  }
  const row = page.getByRole("button", { name: `Favourite: ${title}` });
  await expect(row).toHaveAttribute("aria-pressed", "true");
  await row.click();
  await expect(row).toHaveAttribute("aria-pressed", "false");
  // The heart turns at once, before the server has it, and a reload too soon cancels the save: reload until it's in.
  await expect(async () => {
    await page.reload();
    await expect(page.getByText("No favourites yet")).toBeVisible({ timeout: 3_000 });
  }).toPass({ timeout: 25_000 });
});

test("a song you played is under Recently played, and the player goes back to its line", async ({ page }) => {
  await signUp(page);
  const title = `続きの歌 ${Date.now()}`;
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に\n星が光る\n\n君の声を探している");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  await page.getByRole("button", { name: "星が光る" }).click();
  await expect(page.getByRole("group", { name: "星が光る" })).toHaveAttribute("aria-current", "true");
  // Leaving the song saves the line you were on (the second, position 1).
  const saved = page.waitForResponse((r) => /"args":\[\d+,1\]\}/.test(r.request().postData() ?? ""));
  await leaveSong(page);
  await saved;

  if (desktop()) {
    await page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Recently played" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toContainText("Recently played");
    await expect(page.getByRole("row", { name: new RegExp(title) })).toContainText("Today");
  }
  // With nothing playing, the phone's mini player and the desktop's player bar offer the song you played last, even
  // after a reload, and open it at the line you were on.
  await page.reload();
  const player = desktop()
    ? page.getByRole("region", { name: "Player" })
    : page.getByRole("complementary", { name: "Now playing" });
  await expect(player).toContainText(title);
  await expect(player).toContainText("line 2 of 3");
  await player
    .getByRole("link", { name: desktop() ? /^Open song/ : title })
    .first()
    .click();
  await expect(page.getByRole("group", { name: "星が光る" })).toHaveAttribute("aria-current", "true");
});

// A stand-in for YouTube's embedded player, so a song's video can play and come to its end without YouTube: the page
// loads it in place of YouTube's player API, and window.fakeYouTube.end() ends the video on screen.
const fakeYouTube = `
(() => {
  const players = [];
  class Player {
    constructor(frame, options) {
      this.frame = frame;
      this.events = options.events || {};
      this.state = -1;
      this.ms = 0;
      this.since = 0;
      players.push(this);
      setTimeout(() => {
        this.ready = true;
        this.events.onReady && this.events.onReady({ target: this });
      }, 50);
    }
    tell(state) {
      this.state = state;
      this.events.onStateChange && this.events.onStateChange({ data: state, target: this });
    }
    playVideo() { this.since = performance.now(); this.tell(1); }
    pauseVideo() { this.ms = this.getCurrentTime() * 1000; this.tell(2); }
    seekTo(seconds) { this.ms = seconds * 1000; this.since = performance.now(); }
    getCurrentTime() { return (this.ms + (this.state === 1 ? performance.now() - this.since : 0)) / 1000; }
    getPlayerState() { return this.state; }
    destroy() {}
  }
  window.YT = { Player };
  window.fakeYouTube = {
    ready() {
      const shown = players.filter((p) => p.frame.isConnected).pop();
      return !!shown && !!shown.ready;
    },
    end() {
      const shown = players.filter((p) => p.frame.isConnected).pop();
      if (shown) { shown.tell(0); }
    },
  };
  window.onYouTubeIframeAPIReady && window.onYouTubeIframeAPIReady();
})();
`;

test("at the end of a song, the next one in the list it was opened from opens and plays", async ({ page }) => {
  await page.route("https://www.youtube.com/iframe_api", (route) =>
    route.fulfill({ contentType: "text/javascript", body: fakeYouTube }),
  );
  await page.route("https://www.youtube-nocookie.com/**", (route) =>
    route.fulfill({ contentType: "text/html", body: "<!doctype html><title>Video</title>" }),
  );
  await signUp(page);
  const stamp = Date.now();
  const titles = [`Autoplay one ${stamp}`, `Autoplay two ${stamp}`];
  for (const [i, title] of titles.entries()) {
    await page.goto("/#/add");
    await page.getByLabel("Song title").fill(title);
    await page.getByLabel("Lyrics").fill(i === 0 ? "夜の空に星が光る" : "君の声を探している");
    await page.getByRole("button", { name: "Save song" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
    await page.getByRole("button", { name: "Choose the video" }).click();
    await page
      .getByLabel("A link from YouTube or YouTube Music")
      .fill(`https://youtu.be/${i === 0 ? "aaaa" : "bbbb"}aaaaaaa`);
    await page.getByRole("button", { name: "Use this video" }).click();
    await expect(page.getByRole("button", { name: "Play", exact: true })).toBeEnabled();
  }

  // Opened from the library, the song has the rest of the list to play next.
  await leaveSong(page);
  if (desktop()) {
    await page
      .getByRole("grid")
      .getByRole("row", { name: /Autoplay/ })
      .first()
      .dblclick();
  } else {
    await page
      .getByRole("main")
      .getByRole("link", { name: /Autoplay/ })
      .first()
      .click();
  }
  const heading = page.getByRole("heading", { level: 1 });
  await expect(heading).toHaveText(/Autoplay/);
  const first = (await heading.textContent())?.trim() ?? "";
  const second = titles.find((t) => t !== first) ?? "";
  const player = page.getByLabel("Player", { exact: true });
  await expect(player).toContainText("Up next");
  await expect(player).toContainText(second);

  // Played to its end, the next song opens, and plays by itself.
  await page.waitForFunction(() => (window as unknown as { fakeYouTube: { ready(): boolean } }).fakeYouTube.ready());
  await page.getByRole("button", { name: "Play", exact: true }).click();
  await expect(page.getByRole("button", { name: "Pause", exact: true })).toBeVisible();
  await page.evaluate(() => (window as unknown as { fakeYouTube: { end(): void } }).fakeYouTube.end());
  await expect(heading).toHaveText(second);
  await expect(page.getByRole("button", { name: "Pause", exact: true })).toBeVisible();
  await expect(player).not.toContainText(first);

  // The previous song is a key away on the desktop, and in the More sheet on the phone.
  if (desktop()) {
    await page.locator("body").press("Shift+P");
  } else {
    await page.getByRole("button", { name: /^More/ }).click();
    await page
      .getByRole("dialog", { name: "More" })
      .getByRole("button", { name: /^Previous song/ })
      .click();
  }
  await expect(heading).toHaveText(first);
  await expect(player).toContainText(second);
  await expect(page.getByRole("button", { name: "Pause", exact: true })).toBeVisible();

  // With autoplay off, a song that ends stays where it is.
  if (desktop()) {
    await page.getByRole("button", { name: "View", exact: true }).click();
    await page.getByRole("menuitemcheckbox", { name: "Autoplay the next song" }).click();
  } else {
    await page.getByRole("button", { name: /^More/ }).click();
    await page.getByRole("dialog", { name: "More" }).getByRole("switch", { name: "Autoplay" }).click();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toHaveCount(0);
  }
  const here = page.url();
  await page.evaluate(() => (window as unknown as { fakeYouTube: { end(): void } }).fakeYouTube.end());
  await expect(page.getByRole("button", { name: "Play", exact: true })).toBeVisible();
  expect(page.url()).toBe(here);
  await expect(heading).toHaveText(first);
  await leaveSong(page);
  await toSettings(page);
  await expect(page.getByRole("switch", { name: "Autoplay" })).toHaveAttribute("aria-checked", "false");
});

test("lyrics that aren't Japanese are shown as written", async ({ page }) => {
  await signUp(page);
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(`Not Japanese ${Date.now()}`);
  await page.getByLabel("Lyrics").fill("我们一起走过的路\n你说过的话我都记得");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByText("These lyrics don't look like Japanese")).toBeVisible();
  await expect(page.locator(".lyrics rt")).toHaveCount(0);
});

// The smoke server has no dictionary.db, so a song's words have no meanings and there are no cards to study; the
// study flow itself is covered by the Go and unit tests.
test("a song's study screen opens from the song and says when there's nothing to study", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `勉強の歌 ${Date.now()}`;

  await page.goto("/");
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に星が光る");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  // The phone's top bar says Study; the desktop's toolbar Study this song.
  await page.getByRole("link", { name: /^Study( this song)?$/ }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Study");
  await expect(page.getByRole("banner").getByText(title)).toBeVisible();
  await expect(page.getByText("No words to study yet")).toBeVisible();
  await expect(page.getByText(/dictionary of word meanings/)).toBeVisible();

  await page.getByRole("link", { name: "Back to the song" }).first().click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  await deleteSong(page);
  expect(errors).toEqual([]);
});

// Without dictionary.db a song's words aren't the dictionary's, so the list has none: the screen opens in its place in
// Learn and says how words come. The list itself is covered by the Go and unit tests.
test("Learn › Words opens in Learn and says how words come, with none yet", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  if (desktop()) {
    // The sidebar's Learn group has Words, between Today and Pinned lines.
    const learnGroup = page.getByRole("navigation", { name: "Main" }).getByRole("group", { name: "Learn" });
    await learnGroup.getByRole("link", { name: "Words" }).click();
    await expect(learnGroup.getByRole("link", { name: "Words" })).toHaveAttribute("aria-current", "page");
  } else {
    await page.goto("/#/words");
    await expect(
      page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Learn", exact: true }),
    ).toHaveAttribute("aria-current", "page");
  }
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Words");
  await expect(page.getByText("No words yet")).toBeVisible();
  // Nothing to practise and nothing to filter.
  await expect(page.getByRole("link", { name: /^Practise/ })).toHaveCount(0);
  await expect(page.getByRole("radiogroup", { name: "Show" })).toHaveCount(0);
  if (!desktop()) {
    await page.getByRole("link", { name: "Back to Learn" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Learn");
  }
  expect(errors).toEqual([]);
});

// The grammar guide needs no dictionary.db: its points are built into the app, and a song's particles carry theirs.
test("the grammar guide lists every point and shows one with the lines of your songs that use it", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const title = `文法の歌 ${Date.now()}`;
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に星が光る\n君の声を探している");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);

  if (desktop()) {
    // The sidebar's Learn group has the Grammar guide, after Pinned lines.
    const learnGroup = page.getByRole("navigation", { name: "Main" }).getByRole("group", { name: "Learn" });
    await learnGroup.getByRole("link", { name: "Grammar guide" }).click();
    await expect(learnGroup.getByRole("link", { name: "Grammar guide" })).toHaveAttribute("aria-current", "page");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Grammar guide");
    await expect(page.getByText("Choose a grammar point")).toBeVisible();
    await page.getByLabel("Filter grammar points by pattern or meaning").fill("subject marker");
  } else {
    // A tile on the Learn tab.
    await page.goto("/#/learn");
    await page.getByRole("link", { name: /^Grammar guide/ }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Grammar guide");
    await page.getByLabel("Search grammar by pattern or meaning").fill("subject marker");
  }
  const points = desktop() ? page.getByRole("navigation", { name: "Grammar points" }) : page.getByRole("main");
  await expect(points.getByRole("link")).toHaveCount(1);
  await points.getByRole("link", { name: /Subject marker/ }).click();
  await expect(page).toHaveURL(/#\/grammar\/ga-subject$/);
  await expect(page.getByRole("heading", { name: "Subject marker" })).toBeVisible();
  await expect(page.getByText("How it's used")).toBeVisible();

  // Your song's line with が, opening the song at that line.
  const line = page.getByRole("link", { name: `夜の空に星が光る, in ${title}` });
  await expect(line).toBeVisible();
  await expect(page.getByText("1 line", { exact: true })).toBeVisible();
  await line.click();
  await expect(page).toHaveURL(/#\/song\/\d+\/line\/0$/);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  expect(errors).toEqual([]);
});

test("the kana chart shows hiragana or katakana, with readings, and a kana large", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  if (desktop()) {
    const learnGroup = page.getByRole("navigation", { name: "Main" }).getByRole("group", { name: "Learn" });
    await learnGroup.getByRole("link", { name: "Kana chart" }).click();
    await expect(learnGroup.getByRole("link", { name: "Kana chart" })).toHaveAttribute("aria-current", "page");
  } else {
    await page.goto("/#/learn");
    await page.getByRole("link", { name: /^Kana chart/ }).click();
  }
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Kana chart");
  const script = page.getByRole("radiogroup", { name: "Script" });
  await expect(script.getByRole("radio", { name: "Hiragana" })).toBeChecked();
  await expect(page.getByRole("button", { name: "し, shi" })).toBeVisible();

  await script.getByRole("radio", { name: "Katakana" }).click();
  await expect(script.getByRole("radio", { name: "Katakana" })).toBeChecked();
  await expect(page.getByRole("button", { name: "シ, shi" })).toBeVisible();
  await expect(page.getByRole("button", { name: "キャ, kya" })).toBeVisible();

  // A kana large, in both scripts: the phone's sheet, the desktop's pane.
  await page.getByRole("button", { name: "ツ, tsu" }).click();
  const large = desktop() ? page.getByRole("complementary", { name: "Kana" }) : page.getByRole("dialog");
  await expect(large.getByText("つ", { exact: true })).toBeVisible();
  await expect(large.getByText("Said tsu")).toBeVisible();

  // The script chosen is remembered on the device.
  await page.reload();
  await expect(page.getByRole("radiogroup", { name: "Script" }).getByRole("radio", { name: "Katakana" })).toBeChecked();
  expect(errors).toEqual([]);
});

test("the dictionary opens from Learn and from search, and says when it isn't installed", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const notInstalled = async () => {
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Dictionary");
    await expect(page.getByText("The dictionary isn't installed")).toBeVisible();
    // The smoke server has no dictionary.db, so there's nothing to search.
    await expect(page.getByRole("searchbox")).toHaveCount(0);
  };

  // Learn's tools have it: the phone's tile, the desktop's card on Today.
  await page.goto("/#/learn");
  await page
    .getByRole("navigation", { name: "Resources and tools" })
    .getByRole("link", { name: /^Dictionary/ })
    .click();
  await notInstalled();

  if (desktop()) {
    // It has no place in the sidebar, whose Learn group is full; Today stays marked, and Ctrl or Cmd+D opens it from
    // anywhere. The desktop project's browser says it's Chrome on Windows, so Mod is Ctrl.
    const learnGroup = page.getByRole("navigation", { name: "Main" }).getByRole("group", { name: "Learn" });
    await expect(learnGroup.getByRole("link", { name: /^Today/ })).toHaveAttribute("aria-current", "page");
    await toLibrary(page);
    await page.keyboard.press("Control+D");
    await notInstalled();

    // The search palette looks up what you typed.
    await toLibrary(page);
    await page.keyboard.press("Control+K");
    const palette = page.getByRole("dialog", { name: "Search or add songs" });
    await palette.getByRole("combobox").fill("空");
    await palette.getByRole("option", { name: "Look up “空” in the dictionary" }).click();
  } else {
    // The search screen looks up what you typed.
    await page.goto("/#/search");
    await page.getByRole("searchbox").fill("空");
    await page.getByRole("link", { name: "Look up “空” in the dictionary" }).click();
  }
  await notInstalled();
  expect(new URL(page.url()).hash).toBe("#/dictionary?q=%E7%A9%BA");
  expect(errors).toEqual([]);
});

test("service calls need a signed-in user", async ({ request }) => {
  const res = await request.post("/wails/runtime", {
    headers: { Origin: "http://localhost:18080", "Content-Type": "application/json" },
    data: {},
  });
  expect(res.status()).toBe(401);
  expect((await res.json()).cause.code).toBe("unauthorized");
});

test("signing out, then back in with the same passkey", async ({ page, request }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  const name = await signUp(page);
  const session = (await page.context().cookies()).find((c) => c.name === "utanabi_session")?.value;
  expect(session).toBeTruthy();

  await toSettings(page);
  await expect(page.getByText(`Signed in as ${name}`)).toBeVisible();
  await page.getByRole("button", { name: "Sign out" }).click();

  // The old session is over on the server, not just forgotten by the browser.
  await expect
    .poll(async () => {
      const res = await request.post("/wails/runtime", {
        headers: { Origin: "http://localhost:18080", Cookie: `utanabi_session=${session}` },
        data: {},
      });
      return res.status();
    })
    .toBe(401);

  // The same passkey signs back in: from the username field's autofill, which Chrome's test authenticator answers
  // by itself (a real phone waits for the person to pick it), or from the button. On a slow machine the sign-in
  // screen may not be up yet on the first look, so keep pressing the button until the library shows.
  const button = page.getByRole("button", { name: "Sign in with a passkey" });
  await expect(async () => {
    if (await button.isVisible()) {
      await button.click({ timeout: 2_000 }).catch(() => {});
    }
    await expect(page.getByRole("heading", { level: 1 })).toContainText(libraryHeading(), { timeout: 3_000 });
  }).toPass({ timeout: 25_000 });
  expect(errors).toEqual([]);
});

test("a new account needs the sign-up code", async ({ page }) => {
  await addAuthenticator(page);
  await page.goto("/");
  // A first visit leads with making an account, and the sign-in field offers saved passkeys in its autofill.
  await expect(page.getByRole("heading", { name: "Welcome to Utanabi" })).toBeVisible();
  await expect(page.getByLabel("Username", { exact: true })).toHaveAttribute("autocomplete", "username webauthn");
  await page.getByLabel("Choose a username").fill("smoke-wrong-code");
  await page.getByLabel("Invite code").fill("not the code at all");
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByText("code isn't right")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Welcome to Utanabi" })).toBeVisible();
});

test("each user's library is their own", async ({ browser }) => {
  const hana = await browser.newPage();
  await signUp(hana);
  const title = `私の歌 ${Date.now()}`;
  await hana.goto("/#/add");
  await hana.getByLabel("Song title").fill(title);
  await hana.getByLabel("Lyrics").fill("夜の空に星が光る");
  await hana.getByRole("button", { name: "Save song" }).click();
  await expect(hana.getByRole("heading", { level: 1 })).toHaveText(title);
  const songPath = new URL(hana.url()).hash;

  const kaze = await (await browser.newContext()).newPage();
  await signUp(kaze);
  await expect(kaze.getByText(title)).toHaveCount(0);
  await kaze.goto(`/${songPath}`);
  await expect(kaze.getByText("This song isn't in your library")).toBeVisible();

  await hana.close();
  await kaze.close();
});

// Makes a user an admin with the admin command, as the server's owner would on its machine.
function makeAdmin(name: string) {
  execFileSync(
    "go",
    [
      "run",
      "./cmd/admin",
      "-data",
      `${process.env.SMOKE_DATA_DIR ?? ".task/smoke-data"}-${test.info().project.name}`,
      "-grant",
      name,
    ],
    {
      cwd: "..",
      stdio: "pipe",
    },
  );
}

async function newcomer(browser: Browser): Promise<Page> {
  const page = await (await browser.newContext()).newPage();
  await addAuthenticator(page);
  return page;
}

test("an admin's invite link signs one new person up", async ({ browser }) => {
  test.setTimeout(120_000);
  const admin = await browser.newPage();
  const name = await signUp(admin);

  // Not an admin yet: invites are off limits.
  await admin.goto("/#/invites");
  await expect(admin.getByText("Only an admin can manage invites.")).toBeVisible();

  makeAdmin(name);
  // The page learns who's an admin when it loads.
  await admin.goto("/#/settings");
  await admin.reload();
  await expect(admin.getByText("Admin", { exact: true }).first()).toBeVisible();
  await admin.getByRole("link", { name: "Admin: people and invites" }).click();
  await admin.getByRole("link", { name: "Manage invites" }).click();
  await admin.getByRole("button", { name: "Make an invite link" }).click();
  const link = ((await admin.getByTestId("invite-link").textContent()) ?? "").trim();
  expect(link).toMatch(/#\/join\/[a-z2-9]{4}(-[a-z2-9]{4}){3}$/);

  // The link opens sign-up with the code filled in.
  const guest = await newcomer(browser);
  await guest.goto(link);
  await expect(guest.getByLabel("Invite code")).toHaveValue(/^[a-z2-9]{4}(-[a-z2-9]{4}){3}$/);
  const guestName = `guest-${Date.now()}`;
  await guest.getByLabel("Choose a username").fill(guestName);
  await guest.getByRole("button", { name: "Continue" }).click();
  await guest.getByRole("button", { name: "Save passkey" }).click();
  await expect(guest.getByRole("heading", { level: 1 })).toContainText(libraryHeading());

  // It worked once; opened again, it leads with signing in, and says why, with no code to sign up with.
  const late = await newcomer(browser);
  await late.goto(link);
  await expect(late.getByText("This invite link has been used already")).toBeVisible();
  await expect(late.getByRole("heading", { level: 1 })).toHaveText("Sign in to Utanabi");
  await expect(late.getByLabel("Invite code")).toHaveValue("");
  await late.getByLabel("Choose a username").fill(`late-${Date.now()}`);
  await late.getByLabel("Invite code").fill(link.split("/").pop() ?? "");
  await late.getByRole("button", { name: "Continue" }).click();
  await expect(late.getByText(/invite has been used or has run out/)).toBeVisible();

  await admin.reload();
  await expect(admin.getByText(`Used by ${guestName}`)).toBeVisible();
});

// A wide window gets the expanded layout: the sidebar beside every screen, the library as a table, and a word's
// sheet as a pane beside the lyrics, which Escape closes.
test("each account can choose a translation service of its own, and only an admin the one for everyone", async ({
  browser,
}) => {
  test.setTimeout(120_000);
  const admin = await browser.newPage();
  makeAdmin(await signUp(admin));
  await admin.goto("/#/settings");
  await admin.reload();
  const menu = admin.getByLabel("Translate with", { exact: true });
  await expect(menu).toBeVisible();
  await menu.selectOption({ label: "DeepL" });
  await expect(admin.getByLabel("The DeepL key")).toBeVisible();
  await expect(admin.getByRole("link", { name: "Get a key from DeepL" })).toHaveAttribute("target", "_blank");

  const member = await (await browser.newContext()).newPage();
  await signUp(member);
  await member.goto("/#/settings");
  await expect(member.getByRole("heading", { name: "Your own service" })).toBeVisible();
  await expect(member.getByLabel("Translate with", { exact: true })).toHaveCount(0);
  await member.getByLabel("Translate my songs with").selectOption({ label: "OpenAI" });
  await expect(member.getByLabel("Your OpenAI key")).toBeVisible();
  // No key yet, so there's nothing to check and nothing to save.
  await expect(member.getByRole("button", { name: "Save and check" })).toBeDisabled();
});

test("an admin puts someone on the beta, suspends them, and restores them", async ({ browser }) => {
  test.setTimeout(120_000);
  const admin = await browser.newPage();
  const adminName = await signUp(admin);
  makeAdmin(adminName);
  const member = await (await browser.newContext()).newPage();
  const memberName = await signUp(member);

  await admin.goto("/#/settings");
  await admin.reload();
  await admin.getByRole("link", { name: "Admin: people and invites" }).click();
  await expect(admin.getByRole("heading", { name: "Admin" })).toBeVisible();
  // The list only leads to each account: nothing on it acts on anyone.
  await expect(admin.getByRole("listitem").getByRole("button")).toHaveCount(0);
  const back = () => admin.getByRole("link", { name: "Back to Admin" }).click();

  // Your own account can't be suspended from the app, and other admins are left to the admin command.
  await admin.getByRole("link", { name: new RegExp(`^${adminName}\\b`) }).click();
  await expect(admin.getByRole("heading", { level: 1 })).toHaveText(adminName);
  await expect(admin.getByRole("button", { name: "Suspend…" })).toHaveCount(0);
  await back();

  await admin.getByRole("link", { name: new RegExp(`^${memberName}\\b`) }).click();
  await expect(admin.getByRole("heading", { level: 1 })).toHaveText(memberName);
  await admin.getByRole("button", { name: "Put on the beta" }).click();
  // The chip in their About section; the page has a Beta heading of its own too.
  const about = admin.getByRole("region", { name: new RegExp(`^About ${memberName}`) });
  await expect(about.getByText("Beta", { exact: true })).toBeVisible();

  await admin.getByRole("button", { name: "Suspend…" }).click();
  await admin.getByRole("button", { name: `Suspend ${memberName}` }).click();
  await expect(admin.getByText("Suspended", { exact: true })).toBeVisible();

  // Their session is over, and their passkey no longer signs them in.
  await member.reload();
  await expect(member.getByRole("heading", { name: "Sign in to Utanabi" })).toBeVisible();
  const button = member.getByRole("button", { name: "Sign in with a passkey" });
  if (await button.isVisible()) {
    await button.click({ timeout: 5_000 }).catch(() => {});
  }
  await expect(member.getByText(/suspended/)).toBeVisible();

  await admin.getByRole("button", { name: `Restore ${memberName}` }).click();
  await expect(admin.getByText("Suspended", { exact: true })).toHaveCount(0);
  await member.reload();
  const again = member.getByRole("button", { name: "Sign in with a passkey" });
  if (await again.isVisible()) {
    await again.click({ timeout: 5_000 }).catch(() => {});
  }
  await expect(member.getByRole("heading", { level: 1 })).toContainText(libraryHeading());

  // Signed out everywhere: the session they had no longer answers. (Their page could sign straight back in, since the
  // test's passkey answers the sign-in screen's autofill by itself, so it's the old session that's checked.)
  const session = (await member.context().cookies()).find((c) => c.name === "utanabi_session")?.value;
  expect(session).toBeTruthy();
  await admin.reload();
  await admin.getByRole("button", { name: "Sign out everywhere" }).click();
  await expect(admin.getByRole("definition").nth(4)).toHaveText("0");
  const origin = new URL(member.url()).origin;
  const res = await member.request.post("/wails/runtime", {
    headers: { Origin: origin, Cookie: `utanabi_session=${session}` },
    data: {},
  });
  expect(res.status()).toBe(401);

  // The server's own setup: the share-sheet shortcut's guide, with this server's share address.
  await back();
  await admin.getByRole("link", { name: /Share-sheet shortcut/ }).click();
  await expect(admin.getByRole("heading", { level: 1 })).toHaveText("Share-sheet shortcut");
  await expect(admin.getByText(`${origin}/?share=`, { exact: true })).toBeVisible();
  await expect(admin.getByRole("img")).toHaveCount(3);
});

test("a wide window has the sidebar, the library's table, and sheets as a side pane", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await page.setViewportSize({ width: 1440, height: 900 });
  await signUp(page);
  const title = `広い歌 ${Date.now()}`;

  await page.goto("/");
  const sidebar = page.getByRole("navigation", { name: "Main" });
  await expect(sidebar.getByRole("link", libraryName())).toHaveAttribute("aria-current", "page");
  await page.goto("/#/add");
  await page.getByLabel("Song title").fill(title);
  await page.getByLabel("Lyrics").fill("夜の空に星が光る\n君の声を探している");
  await page.getByRole("button", { name: "Save song" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  // The desktop's song view has Study this song in its toolbar; a wide touch screen keeps the phone's, with Study.
  await expect(
    page.getByRole("link", desktop() ? { name: "Study this song" } : { name: "Study", exact: true }),
  ).toBeVisible();

  await openReading(page);
  await page
    .getByRole("radiogroup", { name: "English" })
    .getByRole("radio", { name: /^Word(s| by word)$/ })
    .click();
  await closeReading(page);
  if (desktop()) {
    // The desktop's word pane sits beside the lyrics, never over them.
    await page.getByRole("group", { name: "夜の空に星が光る" }).getByRole("button", { name: /^星/ }).click();
    const word = page.getByRole("region", { name: /星/ });
    await expect(word.getByRole("heading", { level: 2 })).toContainText("星");
    const wordLeft = (await word.boundingBox())?.x ?? 0;
    const right = await page.locator(".lyrics").evaluate((el) => el.getBoundingClientRect().right);
    expect(right).toBeLessThanOrEqual(wordLeft);
  } else {
    // A wide touch screen opens the word sheet as a side pane.
    const pane = page.locator("dialog.pane");
    await expect(pane).toHaveCount(0);
    await page.getByRole("group", { name: "夜の空に星が光る" }).getByRole("button", { name: /^星/ }).click();
    await expect(pane).toBeVisible();
    // The pane isn't modal: the lyrics beside it still answer, and move over to make room.
    const paneLeft = (await pane.boundingBox())?.x ?? 0;
    const lyricsRight = await page.locator(".lyrics").evaluate((el) => el.getBoundingClientRect().right);
    expect(lyricsRight).toBeLessThanOrEqual(paneLeft);
    await page.keyboard.press("Escape");
    await expect(pane).toHaveCount(0);
  }

  // On the song view both interfaces have the sidebar as a rail, whose Songs leads back to the library: a table on
  // the desktop, and the phone's list, wider, on a wide touch screen.
  await sidebar.getByRole("link", { name: "Songs", exact: true }).click();
  if (desktop()) {
    // A click selects the row and shows it in the details pane; right-click has its actions; Enter opens it.
    const row = page.getByRole("grid", { name: "Songs" }).getByRole("row", { name: new RegExp(title) });
    await row.click();
    await expect(row).toHaveAttribute("aria-selected", "true");
    const details = page.getByRole("complementary", { name: "Song details" });
    await expect(details.getByRole("heading", { name: title })).toBeVisible();
    await expect(details.getByRole("link", { name: "Study this song" })).toBeVisible();
    await row.click({ button: "right" });
    await expect(page.getByRole("menuitem", { name: /^Play/ })).toBeVisible();
    await page.keyboard.press("Escape");
    await page.getByRole("grid", { name: "Songs" }).focus();
    await page.keyboard.press("Enter");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(title);
  } else {
    const songs = page.getByRole("region", { name: "All songs" });
    await songs.getByRole("link", { name: new RegExp(title) }).click();
  }
  await deleteSong(page);

  expect(errors).toEqual([]);
});

test("the desktop sidebar marks where you are, goes places by shortcut, and is a rail in a narrow window", async ({
  page,
}) => {
  test.skip(!desktop(), "the sidebar's groups, shortcuts, and rail are the desktop's");
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await signUp(page);
  const sidebar = page.getByRole("navigation", { name: "Main" });

  await expect(sidebar.getByRole("group", { name: "Library" }).getByRole("link", { name: /^Songs\b/ })).toHaveAttribute(
    "aria-current",
    "page",
  );
  // Study things are in Learn, never in the library: the only way to pinned lines is the sidebar's Learn group.
  await expect(page.getByRole("main").getByRole("link", { name: /Pinned/ })).toHaveCount(0);
  await expect(sidebar.getByRole("group", { name: "Library" }).getByRole("link", { name: /Pinned/ })).toHaveCount(0);
  const pinned = sidebar.getByRole("group", { name: "Learn" }).getByRole("link", { name: /^Pinned lines/ });
  await pinned.click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Pinned lines");
  await expect(pinned).toHaveAttribute("aria-current", "page");
  // Its breadcrumb leads back to Learn, whose first place is Today.
  const today = sidebar.getByRole("group", { name: "Learn" }).getByRole("link", { name: /^Today/ });
  await page.getByRole("navigation", { name: "Breadcrumb" }).getByRole("link", { name: "Learn" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Today");
  await expect(today).toHaveAttribute("aria-current", "page");
  await expect(page.getByRole("heading", { name: "Today's review" })).toBeVisible();
  await expect(page.getByText("Nothing to review now")).toBeVisible();

  // The desktop project's browser says it's Chrome on Windows, whatever it runs on, so Mod is Ctrl.
  await page.keyboard.press("Control+3");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Words");
  await expect(sidebar.getByRole("group", { name: "Learn" }).getByRole("link", { name: "Words" })).toHaveAttribute(
    "aria-current",
    "page",
  );
  await page.keyboard.press("Control+4");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Pinned lines");
  await expect(pinned).toHaveAttribute("aria-current", "page");
  await page.keyboard.press("Control+2");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Today");
  await expect(today).toHaveAttribute("aria-current", "page");
  await page.keyboard.press("Control+1");
  await expect(page.getByRole("heading", { level: 1 })).toContainText(libraryHeading());
  // Nothing's playing, so there's no player bar.
  await expect(page.getByRole("region", { name: "Player" })).toHaveCount(0);

  // Below 1000px wide the sidebar is a rail of icons, each named by a tooltip with its shortcut.
  await page.setViewportSize({ width: 900, height: 800 });
  const songs = sidebar.getByRole("link", { name: "Songs", exact: true });
  await expect(songs).toBeVisible();
  await expect(songs).not.toContainText("Songs");
  await songs.hover();
  await expect(page.locator(".k-tooltip")).toContainText("Songs");
  await expect(page.locator(".k-tooltip kbd")).toHaveText(/^(⌘1|Ctrl\+1)$/);

  expect(errors).toEqual([]);
});
