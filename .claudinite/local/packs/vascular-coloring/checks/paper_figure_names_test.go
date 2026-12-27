package checks

import "testing"

func TestPaperFigureNamesFiresOnARawExtractionName(t *testing.T) {
	f := "references/smith-2024-vessels/figures/img-003.png"
	fs := run(t, paperFigureNames, map[string]string{f: "x"}, f)
	wantCount(t, fs, 1)
	wantMatch(t, fs[0].Sentence, `not figN_<short-name>`)
}

func TestPaperFigureNamesIsQuietOnConformingFiguresPanelsAndDocs(t *testing.T) {
	a := "references/smith-2024-vessels/figures/fig3_2D_MIP_and_skeleton.png"
	b := "references/smith-2024-vessels/figures/panels/VESSEL_row1.png"
	c := "references/smith-2024-vessels/figures/README.md"
	fs := run(t, paperFigureNames, map[string]string{a: "x", b: "x", c: "x"}, a, b, c)
	wantCount(t, fs, 0)
}
