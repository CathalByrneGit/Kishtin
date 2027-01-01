//go:build js

package diskfree

import "errors"

// Of reports no disk: the browser demo has none to measure.
func Of(string) (Space, error) {
	return Space{}, errors.New("disk space is not available in the browser")
}
