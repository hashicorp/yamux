// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package yamux

import (
	"bytes"
	"errors"
	"io"
	"math/rand"
	"testing"
	"testing/iotest"
)

func TestRecvBuffer_MatchesBytesBuffer(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var got recvBuffer
	var want bytes.Buffer

	for i := 0; i < 20000; i++ {
		if rng.Intn(2) == 0 {
			data := make([]byte, rng.Intn(3*recvChunkSize))
			rng.Read(data)
			n, err := got.fill(bytes.NewReader(data), len(data))
			if err != nil || n != len(data) {
				t.Fatalf("fill: n=%d err=%v, want n=%d", n, err, len(data))
			}
			want.Write(data)
		} else {
			size := rng.Intn(4 * recvChunkSize)
			a, b := make([]byte, size), make([]byte, size)
			n := got.Read(a)
			m, _ := want.Read(b)
			if n != m || !bytes.Equal(a[:n], b[:m]) {
				t.Fatalf("read mismatch at step %d: n=%d want=%d", i, n, m)
			}
		}
		if got.Len() != want.Len() {
			t.Fatalf("len=%d want=%d", got.Len(), want.Len())
		}
		if max := got.Len() + 2*recvChunkSize; got.Cap() > max {
			t.Fatalf("cap=%d exceeds %d", got.Cap(), max)
		}
		if got.Len() == 0 && got.Cap() != 0 {
			t.Fatalf("drained buffer still holds %d bytes", got.Cap())
		}
	}
}

func TestRecvBuffer_FillErrors(t *testing.T) {
	var b recvBuffer
	if n, err := b.fill(bytes.NewReader(nil), 10); n != 0 || err != nil {
		t.Fatalf("EOF: n=%d err=%v", n, err)
	}
	if b.Cap() != 0 {
		t.Fatalf("empty buffer holds %d bytes", b.Cap())
	}

	boom := errors.New("boom")
	src := io.MultiReader(bytes.NewReader([]byte("abc")), iotest.ErrReader(boom))
	if n, err := b.fill(src, 10); n != 3 || err != boom {
		t.Fatalf("error: n=%d err=%v", n, err)
	}
	p := make([]byte, 10)
	if n := b.Read(p); string(p[:n]) != "abc" {
		t.Fatalf("got %q", p[:n])
	}
}
