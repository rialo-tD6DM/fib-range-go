package fib

import (
	"testing"
)

func TestRange(t *testing.T) {
	tests := []struct {
		name    string
		start   int
		count   int
		want    []string
		wantErr bool
	}{
		{name: "first value", start: 0, count: 1, want: []string{"0"}},
		{name: "first five", start: 0, count: 5, want: []string{"0", "1", "1", "2", "3"}},
		{name: "middle range", start: 5, count: 4, want: []string{"5", "8", "13", "21"}},
		{name: "past sixty four bits", start: 90, count: 1, want: []string{"2880067194370816120"}},
		{name: "negative start", start: -1, count: 3, wantErr: true},
		{name: "zero count", start: 0, count: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Range(tt.start, tt.count)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Range(%d, %d) error = %v, wantErr %v", tt.start, tt.count, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("Range(%d, %d) returned %d values, want %d", tt.start, tt.count, len(got), len(tt.want))
			}
			for i, want := range tt.want {
				if got[i].String() != want {
					t.Fatalf("Range(%d, %d)[%d] = %s, want %s", tt.start, tt.count, i, got[i].String(), want)
				}
			}
		})
	}
}

func TestAt(t *testing.T) {
	got, err := At(12)
	if err != nil {
		t.Fatalf("At(12) error = %v", err)
	}
	if got.String() != "144" {
		t.Fatalf("At(12) = %s, want 144", got.String())
	}

	if _, err := At(-1); err == nil {
		t.Fatal("At(-1) error = nil, want error")
	}
}
