package checks

import (
	"fmt"
	"regexp"

	"claudinite.com/checksdk"
)

// The paper-intake skill commits each real figure as figN_<short-name>.png
// directly under the paper's figures folder; panel crops live one level down.
var (
	figureImage = regexp.MustCompile(`^references/([^/_][^/]*)/figures/([^/]+\.png)$`)
	figureName  = regexp.MustCompile(`^fig[0-9]+[a-z]?_[A-Za-z0-9_-]+\.png$`)
)

func init() {
	checksdk.Register(checksdk.Check{
		ID:     "paper-figure-names",
		Tags:   []string{"world"},
		OnFail: "block",
		Since:  "2026-12-06",
		Doc:    ".claudinite/local/packs/vascular-coloring/skills/paper-intake/SKILL.md",
		Why:    "a figure's name carries its number and subject, which the figure README and the digest link by; an extraction-numbered or download-named PNG cannot be matched to its description",
		Run:    paperFigureNames,
	})
}

func paperFigureNames(repo checksdk.Repo) []checksdk.Finding {
	var out []checksdk.Finding
	for _, file := range repo.Tracked() {
		m := figureImage.FindStringSubmatch(file)
		if m == nil || figureName.MatchString(m[2]) {
			continue
		}
		out = append(out, checksdk.Finding{
			Path:     file,
			Sentence: fmt.Sprintf("figure %q is not figN_<short-name>.png", m[2]),
			Fix:      "git mv it to references/" + m[1] + "/figures/figN_<short-name>.png, as the paper-intake skill's step 5 names it",
		})
	}
	return out
}
