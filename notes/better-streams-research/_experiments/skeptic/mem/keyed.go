package fixture

import "github.com/bilus/live-templ/live"

// K is a page state holding every row, for a keyed loop.
type K struct {
	Items []*Item
	Count int
}

func mountK(lv live.Ctx) (*K, error) {
	rows := load()
	k := &K{Count: len(rows)}
	for i := range rows {
		it := rows[i]
		k.Items = append(k.Items, &it)
	}
	return k, nil
}

// Toggle flips one row in the state.
func (k *K) Toggle(lv live.Ctx, id int) {
	it := k.Items[id-1]
	it.Active = !it.Active
}

// Noop changes nothing.
func (k *K) Noop(lv live.Ctx) {}

func statusOf(it *Item) string {
	if it.Active {
		return "active"
	}
	return "inactive"
}
