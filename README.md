# Senta knowledge base

Markdown notes on using Senta, Mongolian ХАБЭА law and standards, document practice and ХАБЭА news,
with a keyword search over them. One Go package, `kb`, with the notes embedded.

Used by:

- `senta-server`: Senta AI's `search_knowledge` tool.
- `senta-control`: the knowledge tools of the MCP gateway (`control.senta.mn/mcp`) that ChatGPT,
  Claude and other assistants read.

This repository is public and every customer and every assistant sees every note: **nothing
customer-specific, personal or secret goes in here.**

## Adding or changing a note

`content/<category>/<slug>.md`, where category is one of:

| category | what |
|---|---|
| `senta` | how to use Senta: steps, exact UI labels, who can do what |
| `law` | Mongolian laws and regulations, summarised per article |
| `standard` | MNS / ISO standards |
| `practice` | HSE document conventions and terminology |
| `news` | summaries of ХАБЭА news (facebook.com/habmongolia) |

```
---
title: <Mongolian title>
category: <category>
source: <official URL(s) and version date, or the Senta revisions it describes>
updated: YYYY-MM-DD
---

<one or two sentence intro>

## <heading that names its subject, e.g. «Ажлын зөвшөөрөл хаах (close-out)»>

<text>
```

- Each `## ` section is one search result and is read on its own: name the subject in the heading,
  keep it under ~1500 characters (the test fails above 3000).
- Mongolian in Cyrillic with Ө/Ү, never Latin letters inside a Cyrillic word (the test checks).
  Add the English term in parentheses once per section; search matches words, so both languages help.
- Laws and standards: summarise in your own words and cite the article on every rule. Never write
  an article number, deadline or amount you didn't read in the official text.
- When the app changes, update the `senta` notes here and bump the version in the app's PR.

`go test ./...` lints every note.

## Releasing a change

1. Merge the pull request here.
2. Tag it: `git tag v0.x.y && git push origin v0.x.y` (next patch number for notes, next minor for code).
3. In `senta-server` and in `senta-control`: `go get github.com/cia-mn/senta-kb@v0.x.y && go mod tidy`,
   and open a pull request with the `go.mod` / `go.sum` change. A note is live after that deploy.

## How search works

Words are lowercased and cut to their first five letters (crude Mongolian stemming), ranked by how
rare they are, with headings and titles counting extra. It misses stem changes such as ажил/ажлын,
so the tool asks the model for base forms and English terms. Replace it with a stemmer or
embeddings if answers start missing notes that exist.
