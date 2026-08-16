package voronoi

import (
	"math"
	"strings"
	"testing"

	"Tessera/internal/geom"
)

// TestClippedDiagramIsStillUsable clips a diagram and then asks it the same questions as
// the one it came from, which is what a caller does with the result.
func TestClippedDiagramIsStillUsable(t *testing.T) {
	_, diagram := diagramOf(t, lattice(5))
	box, err := geom.BoxOf(lattice(5))
	if err != nil {
		t.Fatalf("BoxOf: %v", err)
	}
	clipped, err := diagram.Clip(box)
	if err != nil {
		t.Fatalf("Clip: %v", err)
	}
	area, err := clipped.CellArea(6)
	if err != nil {
		t.Fatalf("CellArea: %v", err)
	}
	if math.Abs(area-1) > 1e-12 {
		t.Fatalf("the clipped cell of site 6 has area %g, want 1", area)
	}
	if _, err := clipped.CellArea(999); err == nil {
		t.Fatalf("a site that is not in the mesh must be reported")
	}
	described := clipped.Describe()
	if !strings.Contains(described, "clipped") {
		t.Fatalf("Describe = %q, which does not say the diagram was clipped", described)
	}
	if !strings.Contains(described, "25 site(s)") {
		t.Fatalf("Describe = %q, which does not count the sites of the mesh", described)
	}
	if clipped.Mesh() != diagram.Mesh() {
		t.Fatalf("the clipped diagram lost the mesh it came from")
	}
}
