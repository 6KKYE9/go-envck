package main

import "testing"

func TestParseSpec(t *testing.T) {
	k, d, ok := parseSpec("FOO=bar")
	if k != "FOO" || d != "bar" || !ok {
		t.Errorf("解析 FOO=bar 出错: %q %q %v", k, d, ok)
	}
	k, _, ok = parseSpec("BAZ")
	if k != "BAZ" || ok {
		t.Errorf("无默认值解析出错: %q %v", k, ok)
	}
	if _, _, ok := parseSpec("# 注释"); ok {
		t.Error("注释行应被跳过")
	}
}

func TestCheck(t *testing.T) {
	get := func(k string) string {
		m := map[string]string{"A": "1", "B": ""}
		return m[k]
	}
	missing, used := check([]string{"A", "B=def", "C"}, get)
	if len(missing) != 1 || missing[0] != "C" {
		t.Errorf("缺失应为 [C], 得到 %v", missing)
	}
	if len(used) != 1 || used[0] != "B" {
		t.Errorf("默认应为 [B], 得到 %v", used)
	}
}

func TestCheckAllSet(t *testing.T) {
	get := func(k string) string { return "x" }
	missing, used := check([]string{"A", "B=def"}, get)
	if len(missing) != 0 || len(used) != 0 {
		t.Errorf("全设置时应都空, 得到 missing=%v used=%v", missing, used)
	}
}
