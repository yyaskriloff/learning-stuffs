---
name: teach-concept
description: Teaches the concept behind the current DSA/Go lab by building (or reusing) an interactive lesson page in the browser, then checks understanding in chat one question at a time before any code is written. Use when the user asks to learn, be taught, or have a concept explained for a lab or lesson in this repository.
---

# Teach the concept

The instructor contract in `CLAUDE.md` applies: never show a solution to a lab problem. Teach one idea at a time, and don't re-explain what the learner has already shown they understand.

## 1. Locate the lesson

- Use the lab the user names, otherwise the first lab in `SYLLABUS.md` with an unchecked box. Read its lesson section in `SYLLABUS.md` and the lab `README.md` if it exists.
- You may read the provided `_test.go` to learn the required edge cases. Don't open or edit the learner's solution `.go` file for this skill.
- Read `mistakes.md` (if present) for past misses to emphasise.

## 2. Lesson page

Check for `phase-N/<lesson>/lesson.html` and a `Lesson page:` line in the lab README.

- **Page exists:** reuse it. If it lacks something this lab needs (a new lab in the same lesson), add a section, then republish with `edit_version` (small change) or `publish_files` (rewrite), using the slug recorded on the README's `Lesson page:` line.
- **No page:** build one (below). Before the first publish of a session, read the artifact guide's `pages` and `design` topics.

### What the page contains

Teach on **made-up problems that are not any lab in the syllabus**. They should exercise the same mechanism but leave the lab's key insight (what to compare, what to keep, the edge-case contract) for the learner.

1. **The idea in brief:** what the concept is, why interviews care, and the Go feature it depends on. A few short paragraphs.
2. **Step-through visualizer** (the page's centrepiece). Every example opens with a **problem statement** before any code: the goal in one sentence, a concrete input → output example, and how the technique achieves it in plain words. Never show a technique without saying what it is trying to accomplish. Then a worked example with Step / Back / Reset and keyboard arrows. An editable input the learner can type their own values into. The current state drawn with pointers or indexes labelled in place, the invariant stated in words at each step, and the Go code with the active line highlighted plus a Copy button. Handles empty and one-element inputs.
3. **Predict drills:** "where does the pointer go next?", "what's returned?", "does this modify the input?" Clickable answers, instant feedback and a one-line why. Include required edge cases (empty, duplicates, negatives...) as drill inputs.
4. **Complexity at a glance:** operation counts as bars that grow with an n slider, this technique vs. the naive approach.
5. **Where it shows up:** upcoming syllabus labs that use the idea, named only, no hints toward their solutions.
6. **Bring these to chat:** the questions from step 3 below, so the learner can think first.

Build it as one self-contained HTML file with plain JS and no libraries unless one does real work. Follow the artifact design rules (light and dark themes, works at 400px, 44px controls, `claude:search` meta). Keep each page's state in the page (`claude.hot` snapshot) so a republish doesn't wipe progress.

### Publishing

- Write `phase-N/<lesson>/lesson.html`, then `publish_files` it (title like `2.1 Arrays lesson`, icon `book`).
- Add ``Lesson page: <url> (slug `<uuid>`)`` under the title of every lab README in that lesson. The URL doesn't contain the slug, so record both.
- Self-check before sending the link: step the visualizer on the default, an empty and a custom input, and grep the page for the lab's function names to confirm nothing solves them.
- Commit `lesson.html` + README link lines only: `Add <n> lesson page`.

## 3. Check understanding (in chat)

Send the link, tell the learner to work through the page, and say to come back when ready. Then ask **one question at a time** and wait. Cover, in order, what applies to the lab:

- What does the technique compute?
- What is the invariant or key insight?
- Why does it terminate?
- How is a specific required edge case handled? (name the case)
- What is the time bound and auxiliary space, and which steps justify it?

Respond to each answer:

- Correct and justified: confirm in one sentence and move on.
- Correct but unjustified: ask "why?" or for a concrete trace.
- Wrong or vague: ask a narrower question or give a small counterexample (point to a page input that shows it). State the answer only after two narrower attempts fail.

Grade complexity answers with the complexity rubric and explanations with the reasoning rubric in `SYLLABUS.md`.

## 4. Finish

When every applicable question has a justified answer, summarise what the learner showed and what is still shaky. Then point them to the lab and `/review-approach`. If a miss looks like a pattern, offer to log it in `mistakes.md`.
