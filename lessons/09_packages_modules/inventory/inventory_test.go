package inventory

import (
	"slices"
	"testing"
)

func TestInventory(t *testing.T) {
	var inv Inventory // the zero value is ready to use
	inv.Add(" Web-02 ", "web")
	inv.Add("WEB-01", "web")
	inv.Add("db-01", "database")

	if inv.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", inv.Len())
	}
	if got := inv.ByRole("web"); !slices.Equal(got, []string{"web-01", "web-02"}) {
		t.Errorf("ByRole(web) = %v", got)
	}
	if got := inv.ByRole("cache"); len(got) != 0 {
		t.Errorf("ByRole(cache) = %v, want empty", got)
	}
	// Tests in the same package can read unexported fields.
	if inv.hosts[0].Name != "web-02" {
		t.Errorf("hosts[0] = %+v", inv.hosts[0])
	}
}
