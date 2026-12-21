//ff:func feature=rules type=util control=iteration dimension=1
//ff:what TestExamples — 한국어 예제를 검사하고 임시로 생성한 코드에 업무 회귀 시험을 실행한다
package tangbiz_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExamples(t *testing.T) {
	if _, err := exec.LookPath("tangdown"); err != nil {
		t.Skip("example integration requires the tangdown CLI")
	}
	if out, err := exec.Command("go", "env", "GOWORK").Output(); err != nil || len(out) < 2 || string(out) == "off\n" {
		t.Skip("example integration requires the sibling modules in go.work")
	}
	dir := t.TempDir()
	src := "../tangdown/bizdemo"
	for _, args := range [][]string{{"check", "md", src}, {"gen", src, "-t", "go", "-o", dir}} {
		if out, err := exec.Command("tangdown", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	data, err := os.ReadFile("testdata/bizdemo_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "bizdemo_test.go"), data, 0600); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("go", append([]string{"test", "-timeout", "30s", "-count=1"}, files...)...).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
