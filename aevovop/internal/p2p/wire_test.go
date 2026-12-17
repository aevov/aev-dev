package p2p

import (
	"bytes"
	"testing"
	"time"
)

func TestChunkMessageRoundTrip(t *testing.T) {
	data := make([]byte, 1000)
	for i := range data {
		data[i] = byte(i * 7)
	}

	chunks, err := chunkMessage(42, data)
	if err != nil {
		t.Fatalf("chunk: %v", err)
	}
	if len(chunks) != 3 {
		t.Fatalf("want 3 chunks for 1000 bytes at 400 per chunk, got %d", len(chunks))
	}

	reasm := NewReassembler()
	var complete []byte
	for i, chunk := range chunks {
		msgID, index, total, body, err := parseChunk(chunk)
		if err != nil {
			t.Fatalf("parse chunk %d: %v", i, err)
		}
		if msgID != 42 {
			t.Fatalf("chunk %d: msgID %d, want 42", i, msgID)
		}
		if int(total) != len(chunks) || int(index) != i {
			t.Fatalf("chunk %d: index %d total %d", i, index, total)
		}
		if len(body) > chunkDataSize {
			t.Fatalf("chunk %d body exceeds data size", i)
		}

		got, err := reasm.Add(7, chunk)
		if err != nil {
			t.Fatalf("reassemble chunk %d: %v", i, err)
		}
		if i < len(chunks)-1 {
			if got != nil {
				t.Fatalf("chunk %d completed the message early", i)
			}
			continue
		}
		complete = got
	}

	if !bytes.Equal(complete, data) {
		t.Fatalf("reassembled data does not match the original")
	}
}

func TestReassemblerSeparatesSenders(t *testing.T) {
	reasm := NewReassembler()

	// Same message ID from two different sender sessions must not merge.
	a := []byte("payload-from-sender-one")
	b := []byte("payload-from-sender-two")

	chunksA, _ := chunkMessage(1, a)
	chunksB, _ := chunkMessage(1, b)

	gotA, err := reasm.Add(100, chunksA[0])
	if err != nil || gotA == nil {
		t.Fatalf("single-chunk message from sender 100: got %v err %v", gotA, err)
	}
	if !bytes.Equal(gotA, a) {
		t.Fatalf("sender 100 payload mismatch")
	}

	gotB, err := reasm.Add(200, chunksB[0])
	if err != nil || gotB == nil {
		t.Fatalf("single-chunk message from sender 200: got %v err %v", gotB, err)
	}
	if !bytes.Equal(gotB, b) {
		t.Fatalf("sender 200 payload mismatch")
	}
}

func TestReassemblerRejectsBadChunks(t *testing.T) {
	reasm := NewReassembler()

	if _, err := reasm.Add(1, []byte("short")); err == nil {
		t.Fatalf("expected error for a chunk shorter than the header")
	}

	// total zero
	bad := make([]byte, chunkHeaderSize)
	bad[4], bad[5] = 0, 0
	if _, err := reasm.Add(1, bad); err == nil {
		t.Fatalf("expected error for zero total")
	}

	// index beyond total
	badIndex := make([]byte, chunkHeaderSize)
	badIndex[4], badIndex[5] = 0, 2 // total 2
	badIndex[6], badIndex[7] = 0, 5 // index 5
	if _, err := reasm.Add(1, badIndex); err == nil {
		t.Fatalf("expected error for index beyond total")
	}
}

func TestReassemblerPruneOld(t *testing.T) {
	reasm := NewReassembler()

	// One chunk of a two-chunk message: a partial that never completes.
	chunks, _ := chunkMessage(9, make([]byte, 900))
	if _, err := reasm.Add(5, chunks[0]); err != nil {
		t.Fatalf("add: %v", err)
	}

	removed := reasm.PruneOld(0)
	if removed != 1 {
		t.Fatalf("prune with zero age removed %d partials, want 1", removed)
	}
	if removed := reasm.PruneOld(time.Hour); removed != 0 {
		t.Fatalf("prune with one hour age removed %d partials, want 0", removed)
	}
}
