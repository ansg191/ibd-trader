package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS

//go:embed all:queries
var queries embed.FS

func GetQuery(name string) (string, error) {
	query, err := queries.ReadFile("queries/" + name + ".sql")
	if err != nil {
		return "", err
	}
	return string(query), nil
}
