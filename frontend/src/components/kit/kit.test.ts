import { createRawSnippet } from "svelte";
import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import Button from "./Button.svelte";
import Card from "./Card.svelte";
import ContextMenu from "./ContextMenu.svelte";
import Dialog from "./Dialog.svelte";
import EmptyState from "./EmptyState.svelte";
import ListRow from "./ListRow.svelte";
import { isSeparator, type MenuEntry } from "./menu";
import Menu from "./Menu.svelte";
import MenuItemsFixture from "./MenuItemsFixture.svelte";
import Popover from "./Popover.svelte";
import NoResults from "./NoResults.svelte";
import Segmented from "./Segmented.svelte";
import Sheet from "./Sheet.svelte";
import Skeleton from "./Skeleton.svelte";
import Switch from "./Switch.svelte";
import Tooltip from "./Tooltip.svelte";
import VirtualList from "./VirtualList.svelte";

const text = (s: string) => createRawSnippet(() => ({ render: () => `<span>${s}</span>` }));
// Markup without Svelte's hydration comments, for the components built on Bits UI, which leave many.
const bare = (body: string) => body.replace(/<!--.*?-->/g, "");

describe("Button", () => {
  it("is a button of its kind", () => {
    const { body } = render(Button, { props: { variant: "primary", children: text("Play") } });
    expect(body).toMatch(/<button[^>]*class="k-button primary[^"]*"[^>]*type="button"/);
    expect(body).toContain("Play");
  });

  it("is a link when it has an address, and a disabled button when disabled", () => {
    expect(render(Button, { props: { href: "#/add", children: text("Add") } }).body).toMatch(/<a[^>]*href="#\/add"/);
    expect(render(Button, { props: { href: "#/add", disabled: true, children: text("Add") } }).body).toMatch(
      /<button[^>]*disabled/,
    );
  });
});

describe("Card", () => {
  it("is a section when it's named, and a plain box when not", () => {
    expect(render(Card, { props: { label: "Your words", children: text("x") } }).body).toMatch(
      /<section[^>]*aria-label="Your words"/,
    );
    expect(render(Card, { props: { children: text("x") } }).body).toMatch(/<div class="k-card/);
  });
});

describe("ListRow", () => {
  it("opens something with a chevron when it's a link or a button", () => {
    const link = render(ListRow, { props: { label: "Account", href: "#/account" } }).body;
    expect(link).toMatch(/<a[^>]*href="#\/account"/);
    expect(link).toContain("chevron");
    const plain = render(ListRow, { props: { label: "Romaji", hint: "Off by default" } }).body;
    expect(plain).toMatch(/<div class="k-row/);
    expect(plain).not.toContain("chevron");
    expect(plain).toContain("Off by default");
  });
});

describe("Switch", () => {
  it("says whether it's on, with its name", () => {
    const on = render(Switch, { props: { checked: true, label: "Romaji" } }).body;
    expect(on).toContain('role="switch"');
    expect(on).toContain('aria-checked="true"');
    expect(on).toContain('aria-label="Romaji"');
    expect(render(Switch, { props: { label: "Romaji" } }).body).toContain('aria-checked="false"');
  });
});

describe("Segmented", () => {
  it("is a radio group with only the chosen option checked and in the tab order", () => {
    const options = [
      { value: "furigana", label: "Furigana" },
      { value: "kanji", label: "Kanji only" },
      { value: "kana", label: "Kana only" },
    ];
    const { body } = render(Segmented, { props: { options, value: "kanji", label: "Japanese" } });
    expect(body).toMatch(/role="radiogroup"[^>]*aria-label="Japanese"/);
    expect(body.match(/aria-checked="true"/g)).toHaveLength(1);
    expect(body).toMatch(/aria-checked="true"[^>]*tabindex="0"[^>]*data-value="kanji"/);
  });

  it("shows an option's detail after its label, as part of its name", () => {
    const options = [
      { value: "", label: "All", detail: "440" },
      { value: "new", label: "New", detail: "140" },
    ];
    const body = bare(render(Segmented, { props: { options, value: "", label: "Show" } }).body);
    expect(body).toMatch(/class="k-segmented[^"]*detailed/);
    expect(body).toMatch(/data-value="new"[^>]*>New<span class="detail[^"]*"> 140<\/span><\/button>/);
  });
});

describe("EmptyState and Skeleton", () => {
  it("says what's empty, with its action", () => {
    const { body } = render(EmptyState, {
      props: { title: "No songs yet", text: "Find one to learn.", action: text("Find a song") },
    });
    expect(body).toContain('role="status"');
    expect(body).toContain("No songs yet");
    expect(body).toContain("Find a song");
  });

  it("draws the rows it's asked for, hidden from screen readers", () => {
    const { body } = render(Skeleton, { props: { rows: 4 } });
    expect(body).toContain('aria-hidden="true"');
    expect(body.match(/class="row/g)).toHaveLength(4);
  });
});

describe("Sheet", () => {
  it("has a grab handle, its title, and Close", () => {
    const body = render(Sheet, { props: { title: "Reading", onclose: () => {}, children: text("aids") } }).body;
    expect(body).toMatch(/class="grabber[ "]/);
    expect(body).toMatch(/<h2 id="([^"]+)"[^>]*>Reading<\/h2>/);
    expect(body).toMatch(/<button[^>]*>Close<\/button>/);
    expect(body).toContain("aids");
  });
});

describe("Dialog", () => {
  it("names itself by its title and offers Cancel beside the action", () => {
    const body = render(Dialog, {
      props: { title: "Delete song?", action: "Delete", danger: true, onaction: () => {}, onclose: () => {} },
    }).body;
    const id = /<h2 id="([^"]+)"/.exec(body)?.[1];
    expect(id).toBeTruthy();
    expect(body).toContain(`aria-labelledby="${id}"`);
    expect(body).toMatch(/Cancel[\s\S]*k-button danger[\s\S]*Delete/);
  });
});

describe("VirtualList", () => {
  const titles = Array.from({ length: 10000 }, (_, i) => `Song ${i + 1}`);
  const row = createRawSnippet((title: () => string) => ({ render: () => `<span class="title">${title()}</span>` }));

  it("draws only the rows in view, out of thousands, with room for the rest", () => {
    const { body } = render(VirtualList<string>, {
      props: { items: titles, row, label: "Songs", rowHeight: 40, fixed: true, count: 12000 },
    });
    const drawn = body.match(/role="listitem"/g)?.length ?? 0;
    expect(drawn).toBeGreaterThan(0);
    expect(drawn).toBeLessThan(40);
    expect(body).toContain("Song 1<");
    expect(body).not.toContain("Song 500<");
    expect(body).toContain("height: 400000px");
    expect(body).toMatch(/role="region"[^>]*aria-label="Songs"/);
    expect(body).toMatch(/aria-setsize="12000"[^>]*aria-posinset="1"/);
  });

  it("is a grid with a header row when it's a table, its rows its own", () => {
    const cells = createRawSnippet((title: () => string, index: () => number) => ({
      render: () => `<div role="row" aria-rowindex="${index() + 2}">${title()}</div>`,
    }));
    const head = createRawSnippet(() => ({ render: () => `<div role="row" aria-rowindex="1">Title</div>` }));
    const { body } = render(VirtualList<string>, {
      props: {
        items: titles,
        row: cells,
        head,
        grid: true,
        multiselectable: true,
        activedescendant: "song-1",
        label: "Songs",
        rowHeight: 40,
        fixed: true,
        count: 12000,
      },
    });
    expect(body).toMatch(/role="grid"[^>]*aria-label="Songs"[^>]*aria-rowcount="12001"/);
    expect(body).toMatch(/aria-multiselectable="true"[^>]*aria-activedescendant="song-1"/);
    expect(body).toMatch(/class="head[^"]*" role="rowgroup"/);
    expect(body).not.toContain('role="listitem"');
    expect(body).toContain('aria-rowindex="2">Song 1<');
  });

  it("scrolls with the page when asked, still drawing only the rows in view, and takes no focus of its own", () => {
    const { body } = render(VirtualList<string>, {
      props: { items: titles, row, label: "Words", rowHeight: 72, fixed: true, page: true },
    });
    expect(body).toMatch(/class="k-virtual[^"]*page[^"]*" role="region" aria-label="Words"/);
    expect(body).not.toMatch(/class="k-virtual[^"]*page[^"]*"[^>]*tabindex/);
    expect(body).toContain("height: 720000px");
    expect((body.match(/role="listitem"/g) ?? []).length).toBeLessThan(40);
  });

  it("shows a skeleton while more rows load", () => {
    const loading = render(VirtualList<string>, {
      props: { items: titles.slice(0, 3), row, label: "Songs", hasMore: true, loadingMore: true },
    }).body;
    expect(loading).toContain("k-skeleton");
    expect(loading).toContain("Loading more");
    const done = render(VirtualList<string>, { props: { items: titles.slice(0, 3), row, label: "Songs" } }).body;
    expect(done).not.toContain("k-skeleton");
  });
});

describe("NoResults", () => {
  it("says what matched nothing, and offers Clear", () => {
    const searched = render(NoResults, { props: { query: "夜", onclear: () => {} } }).body;
    expect(searched).toContain("No results");
    expect(searched).toContain("Nothing matches “夜”.");
    expect(searched).toMatch(/<button[^>]*>(<!---->)?Clear(<!---->)?<\/button>/);
    expect(render(NoResults, { props: { filtered: true, onclear: () => {} } }).body).toContain(
      "Nothing matches these filters.",
    );
    expect(render(NoResults, { props: { query: "夜", filtered: true, onclear: () => {} } }).body).toContain(
      "with these filters",
    );
  });
});

const songActions: MenuEntry[] = [
  { label: "Play", shortcut: "Space", onselect: () => {} },
  { label: "Export", disabled: true, onselect: () => {} },
  { separator: true },
  { label: "Delete song", danger: true, onselect: () => {} },
];

describe("Menu", () => {
  it("is a button that says it opens a menu, and whether it's open", () => {
    const closed = bare(render(Menu, { props: { label: "Song", items: songActions } }).body);
    expect(closed).toMatch(/<button[^>]*aria-haspopup="menu"[^>]*aria-expanded="false"[^>]*class="k-button secondary/);
    expect(closed).toContain(">Song</button>");
    const open = bare(render(Menu, { props: { label: "Song", items: songActions, open: true } }).body);
    expect(open).toContain('aria-expanded="true"');
  });

  it("shows only its icon when it has one, named by its label", () => {
    const body = bare(render(Menu, { props: { label: "More", items: songActions, icon: text("…") } }).body);
    expect(body).toMatch(/<button[^>]*aria-label="More"/);
    expect(body).not.toContain(">More<");
  });

  it("lists its actions as menu items, with shortcuts, a separator, and danger and disabled marked", () => {
    const body = bare(render(MenuItemsFixture, { props: { items: songActions } }).body);
    expect(body).toContain('role="menu"');
    expect(body.match(/role="menuitem"/g)).toHaveLength(3);
    expect(body).toMatch(/<span class="label">Play<\/span>\s*<kbd class="k-kbd">Space<\/kbd>/);
    expect(body).toMatch(/class="k-menu-item"[^>]*aria-disabled="true"[^>]*>\s*<span class="label">Export/);
    expect(body).toMatch(/class="k-menu-separator"[^>]*role="separator"/);
    expect(body).toMatch(/class="k-menu-item danger"[^>]*>\s*<span class="label">Delete song/);
  });

  it("lists a choice that's on or off as a checkbox item, with a check when it's on", () => {
    const items = [
      { label: "Romaji", checked: true, onselect: () => {} },
      { label: "Video off", checked: false, onselect: () => {} },
    ];
    const body = bare(render(MenuItemsFixture, { props: { items } }).body);
    expect(body.match(/role="menuitemcheckbox"/g)).toHaveLength(2);
    expect(body).toMatch(/aria-checked="true"[^>]*>\s*<span class="check"[^>]*><svg[^>]*lucide-check/);
    expect(body).toMatch(
      /aria-checked="false"[^>]*>\s*<span class="check"[^>]*><\/span>\s*<span class="label">Video off/,
    );
  });

  it("tells a separator from an action", () => {
    expect(songActions.map(isSeparator)).toEqual([false, false, true, false]);
  });
});

describe("ContextMenu", () => {
  it("wraps its children in the area that answers a right-click", () => {
    const body = bare(render(ContextMenu, { props: { items: songActions, children: text("夜に駆ける") } }).body);
    expect(body).toMatch(/<div[^>]*data-context-menu-trigger=""[^>]*class="k-context"[^>]*><span>夜に駆ける<\/span>/);
  });
});

describe("Popover", () => {
  it("is a button that says it opens a dialog", () => {
    const body = bare(render(Popover, { props: { label: "Reading", children: text("aids") } }).body);
    expect(body).toMatch(/<button[^>]*aria-haspopup="dialog"[^>]*aria-expanded="false"/);
    expect(body).toContain(">Reading</button>");
  });
});

describe("Tooltip", () => {
  it("names its button by its text, waits a moment before showing, and is in the tab order", () => {
    const body = bare(render(Tooltip, { props: { text: "Play", shortcut: "Space", children: text("▶") } }).body);
    expect(body).toMatch(/<button[^>]*data-delay-duration="500"[^>]*tabindex="0"[^>]*aria-label="Play"/);
    expect(body).toContain("<span>▶</span>");
  });

  it("goes on an element of your own when given one", () => {
    const trigger = createRawSnippet<[{ props: Record<string, unknown> }]>((args) => ({
      render: () => `<a data-trigger="${"data-tooltip-trigger" in args().props}">Help</a>`,
    }));
    const body = bare(render(Tooltip, { props: { text: "Help", trigger } }).body);
    expect(body).toContain('<a data-trigger="true">Help</a>');
  });
});
