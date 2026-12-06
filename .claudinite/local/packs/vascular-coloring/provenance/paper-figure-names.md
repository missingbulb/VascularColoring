## 2026-12-06 · born · converted from the paper-intake skill's step 5
- **Reason:** each real figure is committed as `figN_<short-name>.png` under the paper's
  `figures/`; all 186 tracked figures already conform, and panel crops sit in `figures/panels/`
  outside the rule. The skill prose stays whole: it also says which images count as real figures and
  what the figure README must describe, which the check does not judge.
- **Actor:** Claudinite task claudinite/prose-to-checks-sweep.
- **Mechanism:** a coded check, because it reads tracked paths against a filename pattern.
- **Landed:** pending
