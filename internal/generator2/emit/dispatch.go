package emit

import (
	"cmp"
	"slices"

	"github.com/bilus/bennu/internal/generator2/info"
)

// dispatchTable is the table of one state type: the events that its
// methods handle.
type dispatchTable struct {
	ctx      info.Param // the Ctx parameter of a template with the state
	receiver info.Param // the state, as a template's parameter
	methods  []string   // sorted, each once
}

// dispatchTables returns one table per type of a handler's receiver,
// sorted by the type as written.
//
//	c.Inc and c.Dec of c *Counter    one table of *Counter with Dec and Inc
func dispatchTables(handlers []info.HandlerAttribute) []dispatchTable {
	byType := map[string]dispatchTable{}
	for _, h := range handlers {
		key := h.Receiver().Type().String()
		table, ok := byType[key]
		if !ok {
			table = dispatchTable{ctx: h.Ctx(), receiver: h.Receiver(), methods: nil}
		}
		if !slices.Contains(table.methods, h.Method()) {
			table.methods = append(table.methods, h.Method())
			slices.Sort(table.methods)
		}
		byType[key] = table
	}
	tables := make([]dispatchTable, 0, len(byType))
	for _, table := range byType {
		tables = append(tables, table)
	}
	slices.SortFunc(tables, func(a, b dispatchTable) int {
		return cmp.Compare(a.receiver.Type().String(), b.receiver.Type().String())
	})
	return tables
}
