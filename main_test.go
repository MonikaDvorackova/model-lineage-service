package main
import "testing"
func TestReachability(t *testing.T) {
    old := nodes
    defer func(){nodes=old}()
    nodes=map[string]Node{"a":{ID:"a"},"b":{ID:"b",Parents:[]string{"a"}}}
    if !reaches("b","a",map[string]bool{}) {t.Fatal("missing ancestor")}
    if reaches("a","b",map[string]bool{}) {t.Fatal("reversed ancestry")}
    if reaches("b","missing",map[string]bool{}) {t.Fatal("unknown ancestor")}
}
