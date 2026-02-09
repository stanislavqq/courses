package power

import "testing"

func TestPower(t *testing.T) {
	type args struct {
		number int
		pow    int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{"2^2", args{2, 2}, 4},
		{"2^3", args{2, 3}, 8},
		{"2^3", args{2, 4}, 16},
		{"2^3", args{25, 3}, 15625},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Power(tt.args.number, tt.args.pow); got != tt.want {
				t.Errorf("Power() = %v, want %v", got, tt.want)
			}
		})
	}
}
