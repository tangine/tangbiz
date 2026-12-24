//ff:func feature=price type=util control=iteration dimension=1
//ff:what TestNumArg — numArg는 float64·int64·int를 float64로 읽고, 없거나 nil이거나 다른 타입이면 오류
package price

import (
	"math"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestNumArg covers every branch of numArg: a missing input, each accepted
// numeric type, a nil or non-numeric value, and NaN or ±Inf.
func TestNumArg(t *testing.T) {
	cases := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"missing", nil, 0, true},
		{"float64", tangine.Backing{tangine.InSpec{Name: "n", Value: 9.99}}, 9.99, false},
		{"int64", tangine.Backing{tangine.InSpec{Name: "n", Value: int64(50)}}, 50, false},
		{"int", tangine.Backing{tangine.InSpec{Name: "n", Value: 3}}, 3, false},
		{"nil", tangine.Backing{tangine.InSpec{Name: "n", Value: nil}}, 0, true},
		{"string", tangine.Backing{tangine.InSpec{Name: "n", Value: "5"}}, 0, true},
		{"NaN", tangine.Backing{tangine.InSpec{Name: "n", Value: math.NaN()}}, 0, true},
		{"+Inf", tangine.Backing{tangine.InSpec{Name: "n", Value: math.Inf(1)}}, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := numArg(tangine.NewContext(), c.backing, "n")
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
