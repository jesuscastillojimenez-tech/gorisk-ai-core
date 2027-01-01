package risk

import "testing"

func TestExceedsLimit(t *testing.T) {
	tests := []struct {
		name              string
		income, requested float64
		want              bool
	}{
		{"above ten incomes", 3000, 35000, true},
		{"exactly ten incomes", 3000, 30000, false},
		{"healthy ratio", 10000, 20000, false},
		{"no income", 0, 100, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExceedsLimit(tt.income, tt.requested); got != tt.want {
				t.Errorf("ExceedsLimit(%v, %v) = %v, want %v", tt.income, tt.requested, got, tt.want)
			}
		})
	}
}
