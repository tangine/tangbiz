//ff:func feature=policy type=rule control=iteration dimension=1
//ff:what TestIsIPInListRule — IsIPInList: IPListSpec·in list 두 경로, 목록 밖, 입력 오류
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsIPInListRule(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("clientIP", "1.2.3.4")
	ctx.Set("badIP", 12345)
	ip := tangine.InSpec{Name: "client-ip", Path: []string{"clientIP"}}
	block := &IPListSpec{Purpose: "blocklist", List: []string{"9.9.9.9", "1.2.3.4"}}
	other := &IPListSpec{Purpose: "whitelist", List: []string{"10.0.0.1"}}
	tests := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"IPListSpec in list", tangine.Backing{ip, block}, 1, false},
		{"IPListSpec not in list", tangine.Backing{other, ip}, -1, false},
		{"in list in list", tangine.Backing{ip, tangine.InSpec{Name: "list", Value: []string{"1.2.3.4"}}}, 1, false},
		{"in list empty", tangine.Backing{ip, tangine.InSpec{Name: "list", Value: []string{}}}, -1, false},
		{"list missing", tangine.Backing{ip}, -1, true},
		{"client-ip missing", tangine.Backing{block}, -1, true},
		{"client-ip wrong type", tangine.Backing{block, tangine.InSpec{Name: "client-ip", Path: []string{"badIP"}}}, -1, true},
	}
	for _, tt := range tests {
		got, ev := IsIPInList(ctx, tt.backing)
		_, isErr := ev.(error)
		if got != tt.want || isErr != tt.wantErr || (!tt.wantErr && ev != nil) {
			t.Errorf("%s: got (%v, %v), want %v err=%v", tt.name, got, ev, tt.want, tt.wantErr)
		}
	}
}
