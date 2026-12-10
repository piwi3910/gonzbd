package gf16

// candidate names a compiled-in kernel and whether the CPU can run it.
type candidate struct {
	name string
	ok   bool
}

// collect builds the usable kernels from candidates, which are listed
// fastest first. A candidate that is not compiled in is skipped.
func collect(cands ...candidate) []PreparedKernel {
	var out []PreparedKernel
	for _, c := range cands {
		if !c.ok {
			continue
		}
		if k := newCKernel(c.name); k != nil {
			out = append(out, k)
		}
	}
	return out
}
