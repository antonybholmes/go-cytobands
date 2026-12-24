package cytobands

import (
	"github.com/antonybholmes/go-dna"
	_ "github.com/mattn/go-sqlite3"
)

// const MAGIC_NUMBER_OFFSET_BYTES = 0
// const BIN_SIZE_OFFSET_BYTES = MAGIC_NUMBER_OFFSET_BYTES + 4
// const BIN_WIDTH_OFFSET_BYTES = BIN_SIZE_OFFSET_BYTES + 4
// const N_BINS_OFFSET_BYTES = BIN_WIDTH_OFFSET_BYTES + 4
// const BINS_OFFSET_BYTES = N_BINS_OFFSET_BYTES + 4

type (
	Cytoband struct {
		Location    *dna.Location `json:"loc"`
		Name        string        `json:"name"`
		GiemsaStain string        `json:"giemsaStain"`
	}
)
