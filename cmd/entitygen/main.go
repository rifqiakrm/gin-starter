package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gin-starter/cmd/entitygen/gen"
)

func main() {
	table := flag.String("table", "", "Table name (e.g. users)")
	schema := flag.String("schema", "public", "Schema name (default=public)")
	migrations := flag.String("migrations", "./db/migrations", "Path to migrations folder")
	outDir := flag.String("out", "./entity", "Output dir for entities (ignored for resource mode)")
	mode := flag.String("mode", "entity", "Generate mode: entity | resource")
	flag.Parse()

	if *table == "" {
		log.Fatal("missing --table")
	}

	// find the SQL migration
	sqlFile, err := gen.FindMigration(*migrations, *schema, *table)
	if err != nil {
		log.Fatalf("migration not found: %v", err)
	}

	// parse SQL
	//tbl, err := gen.ParseSQL(sqlFile)
	//if err != nil {
	//	log.Fatalf("parse error: %v", err)
	//}

	// parse SQL or VIEW
	var tbl *gen.Table
	data, _ := os.ReadFile(sqlFile)
	lower := strings.ToLower(string(data))
	if strings.Contains(lower, "create view") || strings.Contains(lower, "create or replace view") {
		tbl, err = gen.ParseViewSQL(sqlFile)
	} else {
		tbl, err = gen.ParseSQL(sqlFile)
	}
	if err != nil {
		log.Fatalf("parse error: %v", err)
	}

	// generate code based on mode
	var code string
	switch *mode {
	case "entity":
		code, err = gen.GenerateEntity(tbl)
	case "resource":
		code, err = gen.GenerateResource(tbl)
	default:
		log.Fatalf("unknown mode: %s (must be entity or resource)", *mode)
	}
	if err != nil {
		log.Fatalf("generate error: %v", err)
	}

	// decide output directory
	var out string
	if *mode == "resource" {
		out = fmt.Sprintf("./modules/%v/resource", *schema)
	} else {
		out = *outDir
	}

	if err := os.MkdirAll(out, 0755); err != nil {
		log.Fatalf("mkdir error: %v", err)
	}

	// write file
	filename := fmt.Sprintf("%s.%s.go", tbl.NameLower, *mode)
	outPath := filepath.Join(out, filename)
	if err := os.WriteFile(outPath, []byte(code), 0644); err != nil {
		log.Fatalf("write error: %v", err)
	}

	fmt.Printf("✅ Generated %s: %s\n", *mode, outPath)
}
