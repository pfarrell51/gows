// creates and loads the album artist database from a CSV file
//
// this is not multi-processing safe

// Bugs

package main

import (
	"database/sql"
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
  path TEXT, owner TEXT, loaded TEXT)`

var csvPath string
var owner string
var debug bool
var helpflag bool

func init() {
	flag.BoolVar(&debug, "debug", false, "true to turn on debugging messages")
	flag.BoolVar(&helpflag, "h", false, "help")
}
func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage: %s [flags] directory-spec [dest]\n", os.Args[0])
		os.Exit(1)
	}
	start := time.Now()
	flag.Usage = func() {
		w := flag.CommandLine.Output() // may be os.Stderr - but not necessarily
		fmt.Fprintf(w, "Usage of %s: [flags] csv-file-spec [owner]\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()
	if helpflag {
		flag.Usage()
		return
	}
	fmt.Printf("debug: %t\n", debug)
	fmt.Printf("os args: %d  num Args %d\n", len(os.Args), len(flag.Args()))

	Process()

	duration := time.Since(start)
	fmt.Printf("# %v\n", duration)
}
func Process() {
	// Open a local file (or use ":memory:" for an in-memory database)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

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
	fmt.Println("doing insert")
	// Insert a record
	result, err := db.Exec(`INSERT INTO albums (artist, album, path) VALUES (?, ?, ?)`,
		`Beatles`, `Help`, `~/Music/flsc/Beatles/Help`)
	if err != nil {
		log.Fatal(err)
	}
	insertedId, err := result.LastInsertId()
	// Query the record
	fmt.Printf("inserted %d, now doing selecti\n", insertedId)
	var artist, album, path string

	rows, err := db.Query(`SELECT artist, album, path FROM albums WHERE id = ?`, insertedId)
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
