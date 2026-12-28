package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type projectUsersResponse struct {
	Project  string   `json:"project"`
	Database string   `json:"database"`
	Users    []string `json:"users"`
	Error    string   `json:"error,omitempty"`
}

func readDotEnv(path string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		out[k] = v
	}
	return out
}

func loadProjectUsers() projectUsersResponse {
	cwd, _ := os.Getwd()
	projectName := filepath.Base(cwd)
	env := readDotEnv(filepath.Join(cwd, ".env"))
	if len(env) == 0 {
		return projectUsersResponse{Project: projectName, Users: []string{}, Error: ".env tidak ditemui dalam folder projek"}
	}
	conn := strings.ToLower(env["DB_CONNECTION"])
	if conn != "mysql" && conn != "mariadb" {
		return projectUsersResponse{Project: projectName, Users: []string{}, Error: "DB_CONNECTION bukan mysql/mariadb"}
	}
	host := env["DB_HOST"]
	if host == "" {
		host = "127.0.0.1"
	}
	port := env["DB_PORT"]
	if port == "" {
		port = "3306"
	}
	dbName := env["DB_DATABASE"]
	if dbName == "" {
		return projectUsersResponse{Project: projectName, Users: []string{}, Error: "DB_DATABASE kosong dalam .env"}
	}
	user := env["DB_USERNAME"]
	if user == "" {
		user = "root"
	}
	pass := env["DB_PASSWORD"]

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?timeout=3s&readTimeout=3s", user, pass, host, port, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return projectUsersResponse{Project: projectName, Database: dbName, Users: []string{}, Error: err.Error()}
	}
	defer db.Close()
	db.SetConnMaxLifetime(5 * time.Second)

	rows, err := db.Query(`SELECT DISTINCT email FROM users WHERE email IS NOT NULL AND email <> '' ORDER BY email ASC LIMIT 500`)
	if err != nil {
		return projectUsersResponse{Project: projectName, Database: dbName, Users: []string{}, Error: err.Error()}
	}
	defer rows.Close()

	var users []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err == nil && strings.TrimSpace(email) != "" {
			users = append(users, strings.TrimSpace(email))
		}
	}
	if users == nil {
		users = []string{}
	}
	return projectUsersResponse{Project: projectName, Database: dbName, Users: users}
}

func (a *AppServer) handleProjectUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, loadProjectUsers())
}
