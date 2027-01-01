package data

import (
	"fmt"
	"sync/atomic"
	"time"
)

var docNumberSeq atomic.Uint64

func nextDocNumber(prefix string) string {
	return fmt.Sprintf("%s%d-%d", prefix, time.Now().UnixNano(), docNumberSeq.Add(1))
}
