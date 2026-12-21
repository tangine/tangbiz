//ff:func feature=policy type=rule control=iteration dimension=1
//ff:what TestHasHeaderRule — HasHeader: HeaderSpec·in header 두 경로, 빈 값·없음, 입력 오류
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestHasHeaderRule(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("headers", map[string]string{"X-Token": "secret", "X-Empty": ""})
	ctx.Set("bad", "not-a-map")
	headers := tangine.InSpec{Name: "headers", Path: []string{"headers"}}
	tests := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"HeaderSpec present", tangine.Backing{headers, &HeaderSpec{Header: "X-Token"}}, 1, false},
		{"HeaderSpec empty value", tangine.Backing{&HeaderSpec{Header: "X-Empty"}, headers}, -1, false},
		{"HeaderSpec absent", tangine.Backing{headers, &HeaderSpec{Header: "X-Other"}}, -1, false},
		{"in header present", tangine.Backing{headers, tangine.InSpec{Name: "header", Value: "X-Token"}}, 1, false},
		{"in header absent", tangine.Backing{headers, tangine.InSpec{Name: "header", Value: "X-Other"}}, -1, false},
		{"headers missing", tangine.Backing{&HeaderSpec{Header: "X-Token"}}, -1, false},
		{"header missing", tangine.Backing{headers}, -1, true},
		{"headers wrong type", tangine.Backing{&HeaderSpec{Header: "X-Token"}, tangine.InSpec{Name: "headers", Path: []string{"bad"}}}, -1, true},
	}
	for _, tt := range tests {
		got, ev := HasHeader(ctx, tt.backing)
		_, isErr := ev.(error)
		if got != tt.want || isErr != tt.wantErr || (!tt.wantErr && ev != nil) {
			t.Errorf("%s: got (%v, %v), want %v err=%v", tt.name, got, ev, tt.want, tt.wantErr)
		}
	}
}
