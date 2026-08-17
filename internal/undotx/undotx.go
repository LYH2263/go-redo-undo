package undotx
import ("os"; "path/filepath"; "strings")
type Log struct { path string; mem []string }
func Open(dir string) *Log { return &Log{path: filepath.Join(dir, "undo.log")} }
func (l *Log) Record(entry string) error { l.mem = append(l.mem, entry); return nil }
func (l *Log) ReadAll() ([]string, error) {
	b, err := os.ReadFile(l.path)
	if err != nil { return nil, err }
	if len(b) == 0 { return nil, nil }
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n"), nil
}
