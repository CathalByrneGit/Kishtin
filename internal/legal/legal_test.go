package legal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The browser demo is a program given to visitors, built from modules the
// programs for a computer never link: their notices go with it.
func TestNoticesCoverTheBrowserDemo(t *testing.T) {
	for _, module := range []string{"github.com/ncruces/go-sqlite3", "github.com/ncruces/go-sqlite3-wasm/v6", "github.com/ncruces/julianday"} {
		assert.Contains(t, Notices(), "--- "+module+" v", module)
	}
}
