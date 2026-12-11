// Command zzscan inspects the actors and actor digests of a BDS world.
package main

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/helix-bedrock/world/dbkey"

	"github.com/helix-bedrock/world/leveldb"
	"github.com/helix-bedrock/world/leveldb/opt"
	"github.com/helix-bedrock/world/leveldb/util"
)

func main() {
	db, err := leveldb.OpenFile(os.Args[1], &opt.Options{ReadOnly: true, Compression: opt.FlateCompression})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = db.Close() }()
	it := db.NewIterator(util.BytesPrefix([]byte(dbkey.ActorPrefix)), nil)
	var sizes []int
	total := 0
	for it.Next() {
		sizes = append(sizes, len(it.Value()))
		total += len(it.Value())
	}
	it.Release()
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	fmt.Println("actors", len(sizes), "total MB", total>>20)
	if len(sizes) > 10 {
		fmt.Println("biggest", sizes[:10])
	}
	big := 0
	for _, s := range sizes {
		if s > 100<<10 {
			big++
		}
	}
	fmt.Println("over 100 KB:", big)
	// digp records: ids per chunk
	it = db.NewIterator(util.BytesPrefix([]byte(dbkey.ActorDigestPrefix)), nil)
	maxIDs, n := 0, 0
	var busiest []byte
	for it.Next() {
		c := len(it.Value()) / 8
		n++
		if c > maxIDs {
			maxIDs = c
			busiest = bytes.Clone(it.Value())
		}
	}
	it.Release()
	fmt.Println("digp records", n, "most ids in one", maxIDs)
	start := time.Now()
	got := 0
	for i := 0; i+8 <= len(busiest); i += 8 {
		v, err := db.Get(append([]byte(dbkey.ActorPrefix), busiest[i:i+8]...), nil)
		if err == nil {
			got += len(v)
		}
	}
	fmt.Println("read busiest chunk's actors:", got>>20, "MB in", time.Since(start))
	_ = bytes.Compare
}
