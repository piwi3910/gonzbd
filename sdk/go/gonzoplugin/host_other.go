//go:build !wasip1

package gonzoplugin

import "errors"

// Transport stands in for the host when the plugin's logic runs outside Gonzo,
// in a test: it receives the operation and its JSON arguments and returns the
// host's envelope, {"ok":<result>} or {"error":{"code":...,"message":...}}.
var Transport func(op string, args []byte) ([]byte, error)

func rawCall(op string, args []byte) ([]byte, error) {
	if Transport == nil {
		return nil, errors.New("not running inside gonzo: set Transport to test")
	}
	return Transport(op, args)
}
