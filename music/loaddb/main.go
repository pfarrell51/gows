// creates and loads the album artist database from a CSV file
//
// this is not multi-processing safe

// Bugs

package main

import (
	"database/sql"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	//	"path"
	"time"

	_ "modernc.org/sqlite"
)

const dbPath = "./albart.db"
const tableName = "albums"
const albumSchema = `CREATE TABLE IF NOT EXISTS ` + tableName + ` (
  id INTEGER PRIMARY KEY, artist TEXT, album TEXT,
  path TEXT, owner TEXT, loaded INTEGER NOT NULL DEFAULT 0)`

var csvPath string
var owner string
var debug bool

func init() {
	flag.BoolVar(&debug, "debug", false, "true to turn on debugging messages")
}
func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage: %s [flags] csv-spec [owner]\n", os.Args[0])
		os.Exit(1)
	}
	start := time.Now()
	flag.Usage = func() {
		w := flag.CommandLine.Output() // may be os.Stderr - but not necessarily
		fmt.Fprintf(w, "Usage of %s: [flags] csv-file-spec [owner]\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()

	csvPath = flag.Arg(0)
	if len(flag.Args()) > 1 {
		owner = flag.Arg(1)
	} else {
		owner = "Pat"
	}
	if debug {
		fmt.Printf("csv: %s, owner: %s\n", csvPath, owner)
	}

	db, _ := setupTable()

	defer db.Close()
	process(db)

	duration := time.Since(start)
	fmt.Printf("# %v\n", duration)
}
func setupTable() (*sql.DB, error) {
	// Open a local file (or use ":memory:" for an in-memory database)
	var db *sql.DB
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	var exists int
	err = db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", tableName).Scan(&exists)
	if err != nil {
		// handle error
	}
	if exists == 0 {
		// Create a table
		_, err = db.Exec(albumSchema)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("created ")
	} else {
		fmt.Println("table already exists")
	}
	return db, nil
}
func process(db *sql.DB) {
	fmt.Println("opening csv ")
	file, err := os.Open(csvPath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	r := csv.NewReader(file)

	records, err := r.ReadAll()
	if err != nil {
		log.Fatal(err)
	} else {
		log.Print("read all worked")
	}

	fmt.Printf("opend and read  csv %d\n", len(records))
	for i, row := range records {
		fmt.Printf("Row %d: %v\n", i, row)
		if false {
			// Insert a record
			result, err := db.Exec(`INSERT INTO albums (artist, album, path, owner, loaded) VALUES (?, ?, ?, ?, ?)`,
				`Beatles`, `Help`, csvPath, owner, false)
			if err != nil {
				log.Fatal(err)
			}
			insertedId, err := result.LastInsertId()
			log.Print("inserted %d", insertedId)
		}
	}
}
func queryDB(db *sql.DB) {
	// Query the record
	var artist, album, path string

	rows, err := db.Query(`SELECT artist, album, path FROM albums `)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		rows.Scan(&artist, &album, &path)
		fmt.Printf("artist: %s  Album: %s path: %s\n", artist, album, path)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

}
