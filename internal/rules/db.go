package rules

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func DBPath(baseDir string) string {
	return filepath.Join(baseDir, "rules.db")
}

func Init(baseDir string) error {
	path := DBPath(baseDir)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE rules(
		rule_name TEXT PRIMARY KEY,
		query_text TEXT NOT NULL,
		description TEXT)`)
	if err != nil {
		return err
	}
	defaults := [][2]string{
		{"ip", "ip="}, {"app", "app="}, {"title", "title="}, {"header", "header="},
		{"body", "body="}, {"domain", "domain="}, {"host", "host="}, {"cert", "cert="},
		{"cert.subject", "cert.subject="}, {"region", "region="}, {"server", "server="},
		{"icp", "icp="}, {"org", "org="}, {"asn", "asn="}, {"ip_country", "ip_country="},
		{"city", "city="}, {"country", "country="}, {"cert.is_valid", "cert.is_valid="},
		{"after", "after="}, {"before", "before="}, {"is_domain", "is_domain="},
		{"banner", "banner="}, {"fid", "fid="},
	}
	for _, d := range defaults {
		_, err = db.Exec(`INSERT INTO rules(rule_name, query_text, description) VALUES(?,?,NULL)`, d[0], d[1])
		if err != nil {
			return err
		}
	}
	return nil
}

func Match(baseDir, q string) (map[string]string, error) {
	db, err := sql.Open("sqlite", DBPath(baseDir))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT rule_name, query_text FROM rules WHERE rule_name LIKE ?`, "%"+q+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var name, text string
		if err := rows.Scan(&name, &text); err != nil {
			return nil, err
		}
		out[name] = text
	}
	return out, nil
}

func Insert(baseDir, name, queryText, desc string) error {
	db, err := sql.Open("sqlite", DBPath(baseDir))
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO rules(rule_name, query_text, description) VALUES(?,?,?)`, name, queryText, desc)
	return err
}