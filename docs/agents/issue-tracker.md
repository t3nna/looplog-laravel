# Local Markdown issue tracker

- Keep each feature under `.scratch/<feature-slug>/`. Save its spec as `spec.md`.
- Save one implementation ticket per `issues/<NN>-<slug>.md`, numbered from `01`. Record dependencies in `Blocked by`.
- Record triage state in a `Status:` field and category in a `Category:` field near the top of the ticket. Use the values in `triage-labels.md`.
- Append discussion and triage notes under `## Comments`.
- To publish, create the appropriate file. To fetch, read the supplied path or find the ticket by number within its feature.

## Wayfinding operations

- Save the map as `.scratch/<effort>/map.md` and each decision ticket as `issues/<NN>-<slug>.md` within that effort.
- Record the question and a `Type:` of `research`, `prototype`, `grilling`, or `task`. List blockers by number in `Blocked by`.
- Take the first open, unclaimed ticket by number whose blockers are all resolved. Save `Status: claimed` before starting work.
- To resolve a ticket, add `## Answer`, set `Status: resolved`, and add a short summary and link under `## Decisions so far` in the map.
