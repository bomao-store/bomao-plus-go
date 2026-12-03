// Package idgen implements the same Snowflake layout as the Java project:
// epoch 2021-01-01, 5 datacenter bits, 5 worker bits, 12 sequence bits.
package idgen

import (
	"sync"
	"time"
)

const epoch int64 = 1609459200000

type Snowflake struct {
	mu        sync.Mutex
	lastStamp int64
	sequence  int64
	workerID  int64
}

func New(workerID int64) *Snowflake {
	return &Snowflake{workerID: workerID & 31}
}

func (s *Snowflake) NextID() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	if now == s.lastStamp {
		s.sequence = (s.sequence + 1) & 4095
		if s.sequence == 0 {
			for now <= s.lastStamp {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		s.sequence = 0
	}
	s.lastStamp = now
	return ((now - epoch) << 22) | (s.workerID << 17) | s.sequence
}

var defaultGenerator = New(1)

func NextID() int64 { return defaultGenerator.NextID() }
