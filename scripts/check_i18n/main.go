// Command check_i18n 校验四语言 catalog 键集一致性（构建期，缺失/多余键即失败）。
//
// 用法（仓库根目录执行）：go run ./scripts/check_i18n
//
// 说明：`mygo i18n check` 对"翻译缺失"只给 warning（回退源语言）；
// 本脚本按 SPEC 验收标准执行更严格的"键集完全一致"检查。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

var langs = []string{"en", "zh-Hans", "ja", "ko"}

const catalogDir = "internal/interfaces/locales"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "i18n check FAILED:", err)
		os.Exit(1)
	}
	fmt.Printf("i18n check OK: %d languages, key sets consistent\n", len(langs))
}

func run() error {
	sets := make(map[string]map[string]bool, len(langs))
	for _, lang := range langs {
		keys, err := readKeys(filepath.Join(catalogDir, lang+".json"))
		if err != nil {
			return fmt.Errorf("%s: %w", lang, err)
		}
		sets[lang] = keys
	}

	source := sets["en"]
	diverged := false
	for _, lang := range langs[1:] {
		var missing, extra []string
		for k := range source {
			if !sets[lang][k] {
				missing = append(missing, k)
			}
		}
		for k := range sets[lang] {
			if !source[k] {
				extra = append(extra, k)
			}
		}
		if len(missing) > 0 || len(extra) > 0 {
			diverged = true
			sort.Strings(missing)
			sort.Strings(extra)
			fmt.Fprintf(os.Stderr, "[%s] missing %v | extra %v\n", lang, missing, extra)
		}
	}
	if diverged {
		return fmt.Errorf("catalog key sets diverge from source language %q", "en")
	}
	return nil
}

// readKeys 读取 catalog JSON，返回消息键集合（排除 @@locale 与 @ 描述键）。
func readKeys(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	keys := make(map[string]bool, len(raw))
	for k := range raw {
		if k == "@@locale" || (len(k) > 0 && k[0] == '@') {
			continue
		}
		keys[k] = true
	}
	return keys, nil
}
