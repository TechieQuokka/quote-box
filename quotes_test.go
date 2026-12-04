package quotebox

import (
	"strings"
	"testing"
)

func TestSelectIndex(t *testing.T) {
	const n = 1655
	fixedRand := func(int) int { return 7 }

	tests := []struct {
		name    string
		args    []string
		want    int
		wantErr string
	}{
		{name: "no args is random", args: nil, want: 7},
		{name: "first", args: []string{"1"}, want: 0},
		{name: "hundredth", args: []string{"100"}, want: 99},
		{name: "last", args: []string{"1655"}, want: 1654},
		{name: "wraps to first", args: []string{"1656"}, want: 0},
		{name: "large wraps", args: []string{"1235135"}, want: 504},
		{name: "max int64", args: []string{"9223372036854775807"}, want: int((9223372036854775807 - 1) % n)},
		{name: "plus sign", args: []string{"+5"}, want: 4},
		{name: "zero", args: []string{"0"}, wantErr: "1 or greater"},
		{name: "negative", args: []string{"-5"}, wantErr: "1 or greater"},
		{name: "string", args: []string{"abc"}, wantErr: "not an integer"},
		{name: "float", args: []string{"1.5"}, wantErr: "not an integer"},
		{name: "empty", args: []string{""}, wantErr: "not an integer"},
		{name: "bigint", args: []string{"99999999999999999999"}, wantErr: "out of range"},
		{name: "too many", args: []string{"1", "2"}, wantErr: "too many arguments"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SelectIndex(tt.args, n, fixedRand)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestEmbeddedQuotes(t *testing.T) {
	quotes, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 1655 {
		t.Fatalf("got %d quotes, want 1655", len(quotes))
	}
	for i, q := range quotes {
		if q.Author == "" || q.Text == "" {
			t.Fatalf("quote #%d has empty field: %+v", i+1, q)
		}
	}
}
