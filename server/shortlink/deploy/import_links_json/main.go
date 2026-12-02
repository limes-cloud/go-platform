package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var validCode = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type report struct {
	Total    int      `json:"total"`    // 输入条目数
	Inserted int      `json:"inserted"` // 新写入条目数
	Existing int      `json:"existing"` // 幂等命中条目数
	Invalid  int      `json:"invalid"`  // 非法条目数
	Conflict int      `json:"conflict"` // 目标冲突条目数
	Errors   []string `json:"errors"`   // 明细
}

func main() {
	var (
		file = flag.String("file", "links.json", "旧 links.json 路径")
		dsn  = flag.String("dsn", os.Getenv("SHORTLINK_DSN"), "MySQL DSN，也可设置 SHORTLINK_DSN")
		app  = flag.String("app", "shortlink", "导入后的后台归属应用")
	)
	flag.Parse()

	if strings.TrimSpace(*dsn) == "" {
		fmt.Fprintln(os.Stderr, "missing -dsn or SHORTLINK_DSN")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var links map[string]string
	if err := json.Unmarshal(raw, &links); err != nil {
		fmt.Fprintln(os.Stderr, "parse links:", err)
		os.Exit(1)
	}
	db, err := sql.Open("mysql", *dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open mysql:", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fmt.Fprintln(os.Stderr, "ping mysql:", err)
		os.Exit(1)
	}

	result, err := importLinks(db, *app, links)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	output, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(output))
	if result.Invalid > 0 || result.Conflict > 0 {
		os.Exit(1)
	}
}

func importLinks(db *sql.DB, app string, links map[string]string) (*report, error) {
	result := &report{Total: len(links)}
	now := time.Now().Unix()
	for rawCode, rawContent := range links {
		code := strings.TrimSpace(rawCode)
		content := strings.TrimSpace(rawContent)
		if !validCode.MatchString(code) {
			result.Invalid++
			result.Errors = append(result.Errors, fmt.Sprintf("invalid code %q", rawCode))
			continue
		}
		if err := validateURL(content); err != nil {
			result.Invalid++
			result.Errors = append(result.Errors, fmt.Sprintf("invalid %s: %v", code, err))
			continue
		}

		var existing string
		err := db.QueryRow("SELECT content FROM shortlink WHERE code = ?", code).Scan(&existing)
		switch {
		case err == nil && existing == content:
			result.Existing++
			continue
		case err == nil:
			result.Conflict++
			result.Errors = append(result.Errors, fmt.Sprintf("conflict %s: existing=%q input=%q", code, existing, content))
			continue
		case !errors.Is(err, sql.ErrNoRows):
			return nil, fmt.Errorf("query %s: %w", code, err)
		}

		_, err = db.Exec(
			"INSERT INTO shortlink (app, code, kind, title, remark, content, status, created_at, updated_at) "+
				"VALUES (?, ?, 'redirect', ?, '', ?, 1, ?, ?)",
			app,
			code,
			code,
			content,
			now,
			now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert %s: %w", code, err)
		}
		result.Inserted++
	}
	return result, nil
}

func validateURL(raw string) error {
	if raw == "" || len(raw) > 2048 {
		return fmt.Errorf("URL must be 1-2048 bytes")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil {
		return fmt.Errorf("URL must be an absolute HTTP/HTTPS URL without userinfo")
	}
	return nil
}
