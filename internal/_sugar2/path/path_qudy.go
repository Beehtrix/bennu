//go:build qudy || generate

package path

//go:generate qudy -runtime -o path_qudy_gen.go path_qudy.go

// Generate writes a ctx followed by a With call for each step of the path: lv.WithField("Stats").
func Generate(ctx string, p Path) string {
	return qudyCapture(func() {
		//`~ctx\
		for _, s := range p {
			switch s.kind {
			case keyStep:
				//`.WithKey(~{s.name})\
			case methodStep:
				//`.WithCall(~"s.name)\
			default:
				//`.WithField(~"s.name)\
			}
		}
	})
}
