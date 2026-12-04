// Package quotebox provides an embedded collection of famous quotes.
package quotebox

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

//go:embed data/quotes.json
var quotesJSON []byte

// Quote is a single entry of the embedded dataset.
type Quote struct {
	Author string `json:"author"`
	Text   string `json:"text"`
}

// Load returns all embedded quotes.
func Load() ([]Quote, error) {
	return decode(quotesJSON)
}

func decode(data []byte) ([]Quote, error) {
	var quotes []Quote
	if err := json.Unmarshal(data, &quotes); err != nil {
		return nil, fmt.Errorf("decode quotes: %w", err)
	}
	if len(quotes) == 0 {
		return nil, errors.New("no quotes available")
	}
	return quotes, nil
}

// SelectIndex returns a 0-based index into a list of n quotes.
// With no args it picks one using randIntN; with one positive integer N it
// returns the index of quote #N, wrapping around with modulo.
func SelectIndex(args []string, n int, randIntN func(int) int) (int, error) {
	switch len(args) {
	case 0:
		return randIntN(n), nil
	case 1:
		num, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return 0, fmt.Errorf("number out of range: %q", args[0])
			}
			return 0, fmt.Errorf("not an integer: %q", args[0])
		}
		if num < 1 {
			return 0, fmt.Errorf("number must be 1 or greater: %d", num)
		}
		return int((num - 1) % int64(n)), nil
	default:
		return 0, fmt.Errorf("too many arguments: %d", len(args))
	}
}
