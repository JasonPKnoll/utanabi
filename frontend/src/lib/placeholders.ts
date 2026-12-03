import {
  SectionKind,
  WordKind,
  type Line,
  type RubyPart,
  type Section,
  type Word,
} from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/songs";
import type { Card, ListedWord } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/features/study";
import type { About } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";

// Stand-in content for skeletons. A screen renders it through its own markup while the real content loads, with its
// text drawn as shimmering bars (the .ph class), so the skeleton takes the real layout's shape: the same fonts, line
// heights, furigana, romaji, and word cards. Only the amounts of text are made up, and they're fixed, so a skeleton
// looks the same on every load.

// A stand-in word: how many characters it has, and whether it's a content word, which gets furigana, a reading, and
// a longer English gloss under it, or a particle.
type Shape = [chars: number, content: boolean];

// The stand-in song's stanzas: two verses and the chorus after each, sung twice the same, and how many characters each
// line has, about as many as a song's lines, 11 to 20, so the skeleton fills a phone's screen the way a song does and
// its first line wraps the way a real one does.
const stanzas: { kind: SectionKind; number: number; label: string; lengths: number[] }[] = [
  { kind: SectionKind.SectionVerse, number: 1, label: "Verse 1", lengths: [17, 14, 19, 12] },
  { kind: SectionKind.SectionChorus, number: 0, label: "Chorus", lengths: [15, 20, 13, 18, 11] },
  { kind: SectionKind.SectionVerse, number: 2, label: "Verse 2", lengths: [16, 12, 19, 14] },
  { kind: SectionKind.SectionChorus, number: 0, label: "Chorus", lengths: [15, 20, 13, 18, 11] },
];

// A line's words: content words of one to four characters, each with a particle after it, as lyrics run, cut to the
// line's length. The sizes turn with the line, so no two lines break the same way.
function shapesOf(chars: number, line: number): Shape[] {
  const sizes = [2, 3, 2, 4, 1, 3];
  const shapes: Shape[] = [];
  let left = chars;
  for (let i = line; left > 0; i++) {
    const size = Math.min(sizes[i % sizes.length] ?? 2, left);
    shapes.push([size, true]);
    left -= size;
    if (left > 0 && i % 3 !== 2) {
      shapes.push([1, false]);
      left--;
    }
  }
  return shapes;
}

function textOf(chars: number, content: boolean): string {
  return (content ? "字" : "の").repeat(chars);
}

function word(index: number, chars: number, content: boolean): Word {
  return {
    firstToken: index,
    lastToken: index,
    text: textOf(chars, content),
    lemma: textOf(chars, content),
    lemmaReading: "",
    lemmaRomaji: "",
    lemmaRomajiMacrons: "",
    romaji: "",
    romajiMacrons: "",
    kind: content ? WordKind.WordContent : WordKind.WordParticle,
    conjClass: "",
    entryId: 0,
    senseIndex: null,
    gloss: "",
    short: content ? "meaning".slice(0, 3 + chars) : "(of)",
    grammar: null,
    steps: [],
    form: "",
    sung: "",
    sungRomaji: "",
    sungRomajiMacrons: "",
  };
}

// Furigana over every other content word, one kana a character: lyrics mix kanji and kana, and furigana only sits
// over kanji.
function rubyOf(index: number, chars: number, content: boolean): RubyPart[] {
  return [{ text: textOf(chars, content), reading: content && index % 4 === 0 ? "か".repeat(chars) : "" }];
}

// A song's lines while it loads.
export function placeholderLines(): Line[] {
  const lines: Line[] = [];
  stanzas.forEach(({ lengths }, stanza) => {
    for (const chars of lengths) {
      const position = lines.length;
      const shapes = shapesOf(chars, position);
      const words = shapes.map(([n, content], i) => word(i, n, content));
      const pieces = shapes.map(([n, content], i) => ({ ruby: rubyOf(i, n, content), word: i }));
      lines.push({
        position,
        stanza,
        text: words.map((w) => w.text).join(""),
        startMs: null,
        ruby: pieces.flatMap((p) => p.ruby),
        romaji: shapes.map(([n]) => "ro".repeat(n)).join(" "),
        romajiMacrons: shapes.map(([n]) => "ro".repeat(n)).join(" "),
        words,
        pieces,
        gloss: "",
        times: [],
        timesBy: "",
      });
    }
  });
  return lines;
}

// The parts of the stand-in song, for the headings over them.
export function placeholderSections(): Section[] {
  let first = 0;
  return stanzas.map(({ kind, number, label, lengths }) => {
    const section = { kind, number, firstLine: first, lastLine: first + lengths.length - 1, again: false, label };
    first += lengths.length;
    return section;
  });
}

// The library's songs while they load: a title and an artist line each, of mixed lengths.
export const placeholderSongs = [
  { title: "A song title", artist: "Artist name" },
  { title: "A longer song title here", artist: "An artist" },
  { title: "Song title", artist: "Artist name here" },
  { title: "Another song title", artist: "Artist" },
  { title: "A song", artist: "An artist name" },
];

// A deck's word cards while they load.
export function placeholderCards(): Card[] {
  const shapes: [label: string, meaning: string][] = [
    ["字字", "a meaning; another"],
    ["字字字", "a meaning"],
    ["字字", "a longer meaning; and more"],
    ["字字字字", "meaning"],
    ["字", "a meaning; another one"],
    ["字字字", "a meaning here"],
  ];
  return shapes.map(([label, meaning], i) => ({
    id: -(i + 1),
    label,
    reading: "かな".repeat(label.length),
    readings: [],
    askReading: true,
    meaning,
    meanings: [],
    line: "",
    wordStart: 0,
    wordText: "",
    linePosition: 0,
    progress: { streak: 0, right: 0, wrong: 0, learned: false, due: true, dueAt: 0 },
  }));
}

// Your words, on Learn › Words, while they load.
export const placeholderWords: ListedWord[] = placeholderCards().map((c, i) => ({
  key: c.id,
  entryId: 0,
  senseIndex: 0,
  cardId: 0,
  label: c.label,
  reading: c.reading,
  meaning: c.meaning,
  partOfSpeech: "noun",
  status: "learning",
  progress: { ...c.progress, streak: i % 3 },
}));

// The About screen's version and credits while they load: the credits run a few lines each, like the real ones.
export const placeholderAbout: About = {
  name: "Utanabi",
  version: "0.0.0",
  platform: "platform",
  shortcutLink: "",
  // The real credits name their licences and links in full, about ten lines each on a phone.
  credits: [
    {
      name: "A source",
      text:
        "Where a part of the app's data comes from, who made it, and the licence it's used under, with the address of " +
        "the licence and of the source itself, and how it was converted for the app, which together run to about ten " +
        "lines on a phone screen.",
    },
    {
      name: "Another source",
      text:
        "Another part of the data, with its copyright, the institute that made it, and the notice its licence asks to " +
        "be shown with every copy, that it comes with no warranty of any kind, and the address where its licence can " +
        "be read in full, about as long again.",
    },
  ],
};
