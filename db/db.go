package db

import (
	"database/sql"
	"path/filepath"
	"strings"
	"sync"

	"github.com/antonybholmes/go-cytobands"
	"github.com/antonybholmes/go-dna"
	"github.com/antonybholmes/go-sys/db"
)

type (
	CytobandDB struct {
		dir string
	}
)

const (
	ChrSql = `SELECT id, chr, start, end, name, giemsa_stain 
		FROM cytobands 
		WHERE chr=:chr 
		ORDER BY chr, start, end`
)

var (
	instance *CytobandDB
	once     sync.Once
)

func Init(dir string) *CytobandDB {
	once.Do(func() {
		instance = &CytobandDB{dir: dir}
	})

	return instance
}

func Cytobands(assembly string, chr string) ([]cytobands.Cytoband, error) {
	var ret = make([]cytobands.Cytoband, 0, 10)

	assembly = strings.ToLower(assembly)

	// normalize
	if assembly == "grch37" {
		assembly = "hg19"
	}

	db, err := sql.Open(db.Sqlite3DB, filepath.Join(instance.dir, assembly+".db"+db.SqliteReadOnlySuffix))

	if err != nil {
		return ret, err //fmt.Errorf("there was an error with the database query")
	}

	defer db.Close()

	rows, err := db.Query(ChrSql, sql.Named("chr", chr))

	if err != nil {
		return ret, err //fmt.Errorf("there was an error with the database query")
	}

	defer rows.Close()

	//var currentExon *GenomicSearchFeature

	var id int

	var start int
	var end int
	var name string
	var giemsaStain string

	for rows.Next() {
		//err := geneRows.Scan(&id, &level, &chr, &start, &end, &strand, &geneSymbol, &geneId, &transcriptId, &exonId)
		if err := rows.Scan(&id, &chr, &start, &end, &name, &giemsaStain); err != nil {
			return ret, err //fmt.Errorf("there was an error with the database query")
		}

		location, err := dna.NewLocation(chr, start, end)

		if err != nil {
			return ret, err
		}

		ret = append(ret, cytobands.Cytoband{Location: location, Name: name, GiemsaStain: giemsaStain})
	}

	if err := rows.Err(); err != nil {
		return ret, err
	}

	return ret, nil
}
