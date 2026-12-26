---
name: writing-style
description: Writing rules for prose that ships in a repository. Use before writing or reviewing a README, a changelog entry, release notes, documentation or a pull request.
---

# Writing style

The rules below apply to prose: documentation, commits, pull requests, error
messages, logs, and the rare comment that stays. The syntax of code follows
the style guide of its language. A semicolon that ends a Java statement is
code. The rule against joining two clauses with one applies to the comment
above that statement.

## Banned words

| Class | English | Vietnamese |
|---|---|---|
| Praise | awesome, powerful, magic, elegant, seamless, robust, comprehensive | tuyệt vời, hoàn hảo, toàn diện, thông minh |
| Self-assessment | clean, simple, nice, better, improved, optimal, smart | tốt hơn, tối ưu, cải thiện, gọn gàng |
| Filler | just, simply, easily, very, quite, highly, significantly | rất, khá, dễ dàng, chỉ cần, vô cùng |
| Self-reference | this commit, this PR, this function, we now | commit này, PR này |
| Empty transitions | additionally, furthermore, moreover, it is worth noting | ngoài ra, hơn nữa |

The English column applies everywhere. A repository whose rules file,
`AGENTS.md` or `CLAUDE.md`, names Vietnamese for commits bans the Vietnamese
column as well.

A technical term that contains a listed word keeps it: `clean architecture`,
`clean up`, `clean-up`, `magic number`, `magic string`,
`Simple Storage Service`. Text in backticks is code and text in double quotes
is a quotation, so neither counts.

## Rules

- Write only facts a reviewer can verify. A performance or cost claim
  carries a number, or it is dropped.
- A number is read twice before it is written down, from two runs of the
  command that produced it.
- A figure that moves on its own is not written down at all. A star count, a
  download count or a follower count ranks two candidates while they are
  being compared, and then stays out of the record. What goes in is what
  holds still: the name, the license, the commit and the reason.
- Short sentences ending in a period. Never join two clauses with an em dash
  or a semicolon. Split them into two sentences.
- ASCII punctuation only. No em dash, en dash, single-character ellipsis or
  curly quotes.
- No pictograph emoji, exclamation marks or rhetorical questions. CLI status
  glyphs carry information, so they are fine.
- Errors and logs name what failed and what to do next.
- The text says what the repository holds now. A plan, a next step or a
  "later" belongs in a ticket or a decision record, not in code, a comment, a
  document or a commit message.
- Nothing refers to the conversation that produced the change. No "as we
  discussed", no "you asked for", no pasted prompt. The reader has the
  repository, not the chat.

Files copied from an upstream project keep their original wording, so they
can be updated by copying them again.

## A second pass

Another writing skill, such as `humanizer` for English or `viet-nhu-nguoi`
for Vietnamese, may read the text a second time. Where it differs from
this file, this file wins. The pass adds no fact: every fact in the text
comes from the author, the code or a cited source.
