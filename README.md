# The Ethiopian Tewahedo Scriptures — a zero-dependency reader

**One file. No install. Works offline. Reads God's Word anywhere.**

`index.html` is the whole thing — the complete 81-book Ethiopian Orthodox Tewahedo
canon (transliteration from the Ge'ez manuscript corpus) *and* the reader, baked into
a single self-contained HTML file with **no external dependencies**: no framework, no
CDN, no fonts to fetch, no server. Open it and read.

37,433 verses across all 81 books, in canonical order by section (Torah/Orit →
Historical → Unique to Ethiopia → Wisdom → Prophets → Deuterocanonical → New Testament).

## Give it to someone

Any one of these works — pick whatever's easiest for the person:

- **A link** — host on GitHub Pages (below), send the URL. Loads once, then reads offline.
- **Email / text** — attach `index.html`. They open it. Done.
- **USB stick / SD card** — copy `index.html`, double-click.
- **Save to phone** — once open, "Add to Home Screen"; opens offline forever.

Nothing to install on their end. It's just a web page that happens to contain a Bible.

## Read it

- Tap **☰** for the book list (grouped by canon section).
- Chapter dropdown + prev/next at the bottom of each chapter.
- **Search** every verse across the whole canon; tap a result to jump to it.
- **☼** toggles light/dark; it remembers your book, chapter, and theme.

## Publish to GitHub Pages (a public link)

```
# in a new PUBLIC repo containing this index.html
git add index.html README.md
git commit -m "Ethiopian Tewahedo Scriptures reader"
git push
# GitHub → repo Settings → Pages → Branch: main / root → Save
# live at https://<user>.github.io/<repo>/
```

That's the whole deploy. The file is static; GitHub Pages just serves it.

## Rebuild the file (if the source text changes)

The reader is generated from the approved corpus at
`~/bailey-home/bible/ethiopian-complete` (`canon.json` + `books/<slug>.md`):

```
go run . -src ~/bailey-home/bible/ethiopian-complete -out index.html
```

Go stdlib only — the *generator* has no dependencies either. `gen.go` parses the
books; `page.go` holds the reader UI. Everything is inlined into `index.html` at build.

## Text & fidelity

- Rendering: **IAM transliteration from the Ge'ez** (Divine Word Restoration Project).
  No post-Constantinian Western English (KJV / WEB / Vulgate lines) — per the canon's
  translation policy.
- The reader shows **exactly** what's in the approved corpus: where the source omits a
  verse number (e.g. 2 Samuel 1 begins at v.2), nothing is invented — the gap is left as
  the manuscript has it.
- **English rendering and Ge'ez script are in progress** — this reader is the
  transliteration layer, shipped now so everyone can read while the English is produced.
