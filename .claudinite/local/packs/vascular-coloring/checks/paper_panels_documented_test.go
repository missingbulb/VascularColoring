package checks

import "testing"

func TestPaperPanelsDocumentedFiresWhenCropScriptAndInventoryAreMissing(t *testing.T) {
	p := "references/smith-2024-vessels/figures/panels/VESSEL_row1.png"
	fs := run(t, paperPanelsDocumented, map[string]string{p: "x"}, p)
	wantCount(t, fs, 2)
	wantMatch(t, fs[0].Sentence, `crop_panels\.py`)
	wantMatch(t, fs[1].Sentence, `panels/README\.md`)
}

func TestPaperPanelsDocumentedFiresOnTheOneMissingFile(t *testing.T) {
	p := "references/smith-2024-vessels/figures/panels/VESSEL_row1.png"
	c := "references/smith-2024-vessels/figures/crop_panels.py"
	fs := run(t, paperPanelsDocumented, map[string]string{p: "x", c: "x"}, p, c)
	wantCount(t, fs, 1)
	wantMatch(t, fs[0].Sentence, `panels/README\.md`)
}

func TestPaperPanelsDocumentedIsQuietWhenDocumentedAndWithoutPanels(t *testing.T) {
	p := "references/smith-2024-vessels/figures/panels/VESSEL_row1.png"
	c := "references/smith-2024-vessels/figures/crop_panels.py"
	r := "references/smith-2024-vessels/figures/panels/README.md"
	f := "references/other-2024-x/figures/fig1_a.png"
	fs := run(t, paperPanelsDocumented, map[string]string{p: "x", c: "x", r: "x", f: "x"}, p, c, r, f)
	wantCount(t, fs, 0)
}
