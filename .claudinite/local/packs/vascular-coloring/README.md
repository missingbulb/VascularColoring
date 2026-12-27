# vascular-coloring — this repo's own pack

The **vessel-image quantification** domain this project works in: gP-CD31 (red) confocal panels
measured for categorize / count / measure. A local pack — declared by hand in
`.claudinite/settings.yaml` with `source: local`, never fingerprinted.

It carries only the imaging-specific part: the research loop, ground-truth discipline and
anti-overfitting stance are `research-project`'s, so reach for that pack for those.

## Checks (`rules`)

| Check | Enforces (≤5 words) | Severity |
|---|---|---|
| `overlay-color-contrast` | no red marks on red signal | blocking |
| `rendered-overlays-untracked` | rendered overlays stay uncommitted | blocking |
| `panel-scale-calibration` | every working figure stays calibrated | blocking |
| `scale-numbers-match-calibration` | quoted µm/px matches its source | blocking |
| `locked-metric-fields` | locked metrics stay reported | blocking |
| `calibration-single-source` | one calibration table, imported | blocking |
| `render-outputs-gitignored` | render directories stay ignored | blocking |
| `paper-folder-indexed` | each paper digested and indexed | blocking |
| `paper-digest-shape` | digest keeps its required sections | blocking |
| `paper-slug-shape` | paper folder is `<author>-<year>-<topic>`, PDF named after it | blocking |
| `paper-figure-names` | figures are committed as `figN_<short-name>.png` | blocking |
| `paper-panels-documented` | panel crops come with `crop_panels.py` and `panels/README.md` | blocking |

The checks are Go, in [`checks/`](checks/). Fixtures: the `*_test.go` files beside them — each
check shown firing on a violating input and quiet on a clean one, run with `go test` in a scratch
module whose `go.mod` carries the stanza `cn check sdk --out <dir>` writes.

## Prose (`RULES.md`)

| Rule (marker) | How enforced |
|---|---|
| `never-self-validate` | prose |
| `progress-visual-assertion` | prose (+ the `vessel-overlay-review` skill) |
| `locked-metric-definitions` | prose (+ `locked-metric-fields`) |
| `per-paper-rollup` | prose |
| `paper-finished-pdf-redundant` | prose (+ the `paper-intake` skill) |
| `trustworthy-numbers` | prose |
| `ask-before-unknown` | prose |

## Skills

| Skill | Trigger |
|---|---|
| [vessel-overlay-review](skills/vessel-overlay-review/SKILL.md) | proposing, revising or reporting on the extraction pipeline |
| [paper-intake](skills/paper-intake/SKILL.md) | a research paper is added to `references/`, or one needs re-processing |
| [image-algorithm-development](skills/image-algorithm-development/SKILL.md) | starting, resuming or iterating on an image detection, segmentation or reading algorithm |
| [algorithm-ideation](skills/algorithm-ideation/SKILL.md) | a version plateaus, a new version starts, or the owner asks for a new approach |
