package checks

import (
	"fmt"
	"regexp"

	"claudinite.com/checksdk"
)

// The paper-intake skill's step 6 freezes the crop coordinates in
// figures/crop_panels.py and inventories the crops in figures/panels/README.md.
var panelImage = regexp.MustCompile(`^references/([^/_][^/]*)/figures/panels/[^/]+\.png$`)

func init() {
	checksdk.Register(checksdk.Check{
		ID:     "paper-panels-documented",
		Tags:   []string{"world"},
		OnFail: "block",
		Since:  "2026-12-27",
		Doc:    ".claudinite/local/packs/vascular-coloring/skills/paper-intake/SKILL.md",
		Why:    "a panel crop with no frozen crop script cannot be regenerated, and one with no inventory has no stated µm/px or caveats, so it cannot be folded into the dataset honestly",
		Run:    paperPanelsDocumented,
	})
}

func paperPanelsDocumented(repo checksdk.Repo) []checksdk.Finding {
	tracked := map[string]bool{}
	for _, f := range repo.Tracked() {
		tracked[f] = true
	}
	var out []checksdk.Finding
	seen := map[string]bool{}
	for _, file := range repo.Tracked() {
		m := panelImage.FindStringSubmatch(file)
		if m == nil || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		base := "references/" + m[1] + "/figures/"
		for _, need := range []string{"crop_panels.py", "panels/README.md"} {
			if !tracked[base+need] {
				out = append(out, checksdk.Finding{
					Path:     file,
					Sentence: fmt.Sprintf("paper %q commits panel crops but no %s", m[1], base+need),
					Fix:      "add " + base + need + " as the paper-intake skill's step 6 describes: frozen crop coordinates, and the panel inventory with µm/px and caveats",
				})
			}
		}
	}
	return out
}
