package sabimport

import "github.com/piwi3910/gonzo/internal/clientimport"

// The rollback copy keeps whole table rows; the helpers are shared with the
// other clients' imports (internal/clientimport).
type rawRow = clientimport.RawRow

var (
	dumpRows     = clientimport.DumpRows
	tableColumns = clientimport.TableColumns
	insertRaw    = clientimport.InsertRaw
	updateRaw    = clientimport.UpdateRaw
)
