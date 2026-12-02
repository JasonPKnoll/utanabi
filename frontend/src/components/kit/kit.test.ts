import { createRawSnippet } from "svelte";
import { render } from "svelte/server";
import { describe, expect, it } from "vitest";

import Button from "./Button.svelte";
import Card from "./Card.svelte";
import Dialog from "./Dialog.svelte";
import EmptyState from "./EmptyState.svelte";
import ListRow from "./ListRow.svelte";
import Segmented from "./Segmented.svelte";
import Sheet from "./Sheet.svelte";
import Skeleton from "./Skeleton.svelte";
import Switch from "./Switch.svelte";

const text = (s: string) => createRawSnippet(() => ({ render: () => `<span>${s}</span>` }));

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
