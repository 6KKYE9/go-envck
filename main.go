package main

import (
	"fmt"
	"os"
	"strings"
)

// 解析一行定义，支持 "KEY" 或 "KEY=默认值" 两种写法。
func parseSpec(line string) (key, def string, hasDef bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	if i := strings.Index(line, "="); i >= 0 {
		return line[:i], line[i+1:], true
	}
	return line, "", false
}

// 检查环境变量是否齐全。
// 返回缺失列表和使用了默认值的列表。
func check(specs []string, get func(string) string) (missing, usedDefault []string) {
	for _, spec := range specs {
		key, _, hasDef := parseSpec(spec)
		if key == "" {
			continue
		}
		val := get(key)
		if val == "" {
			if hasDef {
				usedDefault = append(usedDefault, key)
			} else {
				missing = append(missing, key)
			}
		}
	}
	return
}

func main() {
	args := os.Args[1:]
	fileMode := false
	var keys []string
	for _, a := range args {
		if a == "-f" || a == "--file" {
			fileMode = true
		} else if a == "-h" || a == "--help" {
			fmt.Println("go-envck 检查环境变量是否齐全")
			fmt.Println("用法: go-envck KEY1 KEY2=默认 ...  （直接列变量名）")
			fmt.Println("      go-envck -f <定义文件>        （文件里每行一个 KEY 或 KEY=默认）")
			return
		} else {
			keys = append(keys, a)
		}
	}

	if fileMode {
		if len(keys) == 0 {
			fmt.Println("给个定义文件")
			return
		}
		data, err := os.ReadFile(keys[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		keys = strings.Split(string(data), "\n")
	}

	missing, used := check(keys, os.Getenv)
	if len(missing) == 0 && len(used) == 0 {
		fmt.Println("OK: 所有必需变量都已设置")
		os.Exit(0)
	}
	for _, k := range missing {
		fmt.Printf("缺失: %s\n", k)
	}
	for _, k := range used {
		fmt.Printf("使用默认: %s\n", k)
	}
	if len(missing) > 0 {
		os.Exit(1)
	}
}
