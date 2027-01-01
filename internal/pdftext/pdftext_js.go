//go:build js

package pdftext

import "errors"

// MaxPages is the most pages read from one file.
const MaxPages = 40

// Pages reads nothing: the PDF engine is not part of the browser demo.
func Pages([]byte) ([]string, error) {
	return nil, errors.New("reading PDFs is not available in the browser")
}
