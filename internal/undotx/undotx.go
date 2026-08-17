package undotx
import ("os"; "path/filepath"; "strings")
type Log struct { path string }
func Open(dir string) *Log { return &Log{path: filepath.Join(dir, "undo.log")} }
func (l *Log) Record(entry string) error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil { return err }
	defer f.Close()
	_, err = f.WriteString(entry + "\n")
	if err != nil { return err }
	return f.Sync()
}
func (l *Log) ReadAll() ([]string, error) {
	b, err := os.ReadFile(l.path)
	if err != nil { return nil, err }
	if len(b) == 0 { return nil, nil }
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n"), nil
}
