//ff:func feature=moderate type=rule control=sequence
//ff:what TestIsVerifiedUser_NonAuthor — a non-Author author gives -1
package moderate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsVerifiedUser_NonAuthor(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("author", "not-an-author")
	got, _ := IsVerifiedUser(ctx, tangine.Backing{tangine.InSpec{Name: "verified", Path: []string{"author", "Verified"}}})
	if got != -1 {
		t.Errorf("got %v, want -1", got)
	}
}
