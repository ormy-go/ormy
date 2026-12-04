package callbacks

import (
	"slices"
	"testing"
)

func TestRelationColumns(t *testing.T) {
	selects, omits := relationColumns(map[string]bool{
		"Account.Number": true,  // selected column of this relation
		"Account.Bank":   false, // omitted column of this relation
		"Account.*":      false,
		"Account.":       true,  // prefix only, no column
		"Accounts.Name":  true,  // another relation with a longer name
		"Pets.Name":      false, // another relation
		"Name":           true,  // column of the parent
	}, "Account.")
	slices.Sort(omits)
	if !slices.Equal(selects, []string{"Number"}) || !slices.Equal(omits, []string{"*", "Bank"}) {
		t.Errorf("got selects %v and omits %v, want [Number] and [* Bank]", selects, omits)
	}
}
