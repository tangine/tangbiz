//ff:func feature=moderate type=rule control=sequence
//ff:what TestIsAdultChannel_NonChannel — a non-Channel channel gives -1
package moderate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsAdultChannel_NonChannel(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("channel", "not-a-channel")
	got, _ := IsAdultChannel(ctx, tangine.Backing{tangine.InSpec{Name: "age-gated", Path: []string{"channel", "AgeGated"}}})
	if got != -1 {
		t.Errorf("got %v, want -1", got)
	}
}
