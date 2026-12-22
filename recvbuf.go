// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package yamux

import (
	"io"
	"sync"
)

const recvChunkSize = 32 * 1024

type recvChunk [recvChunkSize]byte

var recvChunkPool = sync.Pool{
	New: func() interface{} { return new(recvChunk) },
}

// recvBuffer is a FIFO of pooled chunks. Unlike bytes.Buffer it never copies to
// grow, and it returns each chunk as soon as it is drained.
// It is not safe for concurrent use.
type recvBuffer struct {
	chunks []*recvChunk
	r      int // read offset in the first chunk
	w      int // write offset in the last chunk
	size   int
}

// Len returns the number of unread bytes.
func (b *recvBuffer) Len() int { return b.size }

// Cap returns the number of bytes held in chunks.
func (b *recvBuffer) Cap() int { return len(b.chunks) * recvChunkSize }

// fill appends up to n bytes from src. Like io.Copy, it does not report io.EOF.
func (b *recvBuffer) fill(src io.Reader, n int) (int, error) {
	total := 0
	for total < n {
		if len(b.chunks) == 0 || b.w == recvChunkSize {
			b.chunks = append(b.chunks, recvChunkPool.Get().(*recvChunk))
			b.w = 0
		}
		end := b.w + n - total
		if end > recvChunkSize {
			end = recvChunkSize
		}
		m, err := src.Read(b.chunks[len(b.chunks)-1][b.w:end])
		b.w += m
		b.size += m
		total += m
		if err != nil {
			if b.size == 0 {
				b.popFront()
			}
			if err == io.EOF {
				err = nil
			}
			return total, err
		}
	}
	return total, nil
}

// Read copies unread bytes into p, returning 0 when the buffer is empty.
func (b *recvBuffer) Read(p []byte) int {
	total := 0
	for total < len(p) && b.size > 0 {
		end := recvChunkSize
		if len(b.chunks) == 1 {
			end = b.w
		}
		m := copy(p[total:], b.chunks[0][b.r:end])
		b.r += m
		b.size -= m
		total += m
		if b.r == end {
			b.popFront()
		}
	}
	return total
}

func (b *recvBuffer) popFront() {
	recvChunkPool.Put(b.chunks[0])
	b.chunks[0] = nil
	b.chunks = b.chunks[1:]
	b.r = 0
	if len(b.chunks) == 0 {
		b.chunks = nil
		b.w = 0
	}
}
