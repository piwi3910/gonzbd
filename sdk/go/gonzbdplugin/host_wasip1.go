//go:build wasip1

package gonzbdplugin

import "errors"

//go:wasmimport gonzbd call
func hostCall(op *byte, opLen uint32, args *byte, argsLen uint32) uint32

//go:wasmimport gonzbd result
func hostResult(dst *byte, capacity uint32) uint32

// Transport is unused inside gonzbd; it exists so code that sets it builds.
var Transport func(op string, args []byte) ([]byte, error)

func rawCall(op string, args []byte) ([]byte, error) {
	if len(args) == 0 {
		args = []byte("{}")
	}
	o := []byte(op)
	n := hostCall(&o[0], uint32(len(o)), &args[0], uint32(len(args)))
	if n == 0 {
		return nil, errors.New("the host did not answer")
	}
	buf := make([]byte, n)
	if got := hostResult(&buf[0], n); got != n {
		return nil, errors.New("the host's answer was cut short")
	}
	return buf, nil
}
