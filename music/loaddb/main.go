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
const albumSchema = " albums (id INTEGER PRIMARY KEY, artist TEXT, album TEXT)"
// , path TEXT, owner TEXT, loaded TEXT)"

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
	fmt.Printf("params: %v\n", flag.Args())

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

	// Create a table
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS ` + albumSchema)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("created, doing insert")
	// Insert a record
	_, err = db.Exec(`INSERT INTO albums (artist, album) VALUES (?, ?)`, `Arlo Guthrie`, `Alice'd Restaurant`)
	if err != nil {
		log.Fatal(err)
	}

	// Query the record
	fmt.Println("inserted, now doing select")
	var artist string
	var album sql.NullString

	err = db.QueryRow(`SELECT artist, album FROM albums WHERE id = ?`, 1).Scan(&artist, &album)
	if err != nil {
		log.Fatal(err)
	}
	if album.Valid {
		fmt.Println("Album:", album.String)
	} else {
		fmt.Println("Album is NULL")
	}
	fmt.Printf("artist: %s  Album: %s\n", artist, album)
}
