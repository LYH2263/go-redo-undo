package undotx_test
import ("testing"; "github.com/LYH2263/go-redo-undo/internal/undotx")
func TestUndoPersisted(t *testing.T) {
	dir := t.TempDir()
	l := undotx.Open(dir)
	if err := l.Record("undo1"); err != nil { t.Fatal(err) }
	l2 := undotx.Open(dir)
	lines, err := l2.ReadAll()
	if err != nil || len(lines) != 1 || lines[0] != "undo1" { t.Fatalf("lines=%v err=%v", lines, err) }
}
