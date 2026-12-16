package archive

import (
	"context"
	"errors"
	"io"
	"sync"
)

const (
	// pipeBuf is the size of one buffer of copyPipelined.
	pipeBuf = 1 << 20
	// pipeBufs is how many buffers circulate: one being filled, one being
	// written, one in between.
	pipeBufs = 3
	// pipeMin is the smallest entry copied through the pipeline; the goroutine
	// and the buffers cost more than they save below it.
	pipeMin = 2 * pipeBuf
)

var pipePool = sync.Pool{New: func() any {
	bufs := make([][]byte, pipeBufs)
	for i := range bufs {
		bufs[i] = make([]byte, pipeBuf)
	}
	return &bufs
}}

// copyPipelined copies r to write with reading (and decoding, and checking the
// entry's checksum) on a goroutine of its own, so the writing of one buffer
// overlaps the reading of the next. It returns the error of r (nil at io.EOF)
// and the error of write separately, so the caller can classify them; once
// write fails, reading stops. size is the expected length of the entry and
// decides whether the pipeline pays off.
func copyPipelined(ctx context.Context, r io.Reader, size int64, write func([]byte) error) (readErr, writeErr error) {
	if size >= 0 && size < pipeMin {
		return copySerial(ctx, r, write)
	}
	set := pipePool.Get().(*[][]byte) //nolint:forcetypeassert // the pool only holds *[][]byte
	defer pipePool.Put(set)
	free := make(chan []byte, pipeBufs)
	full := make(chan []byte, pipeBufs)
	for _, b := range *set {
		free <- b
	}
	stop := make(chan struct{})
	var rerr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(full)
		for {
			var b []byte
			select {
			case b = <-free:
			case <-stop:
				return
			}
			n, err := fillBuf(r, b)
			if n > 0 {
				select {
				case full <- b[:n]:
				case <-stop:
					return
				}
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					rerr = err
				}
				return
			}
			if ctx.Err() != nil {
				rerr = ctx.Err()
				return
			}
		}
	}()
	var werr error
	for b := range full {
		if werr == nil {
			if werr = write(b); werr != nil {
				close(stop)
			}
		}
		free <- b[:cap(b)]
	}
	if werr == nil {
		close(stop)
	}
	<-done
	return rerr, werr
}

// copySerial is copyPipelined without the goroutine.
func copySerial(ctx context.Context, r io.Reader, write func([]byte) error) (readErr, writeErr error) {
	buf := make([]byte, 256<<10)
	for {
		if err := ctx.Err(); err != nil {
			return err, nil
		}
		n, err := r.Read(buf)
		if n > 0 {
			if werr := write(buf[:n]); werr != nil {
				return nil, werr
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, nil
			}
			return err, nil
		}
	}
}

// fillBuf reads until b is full or r ends. Unlike io.ReadFull it leaves an
// io.ErrUnexpectedEOF of r as it is: for a compressed stream that is damage,
// not the end of the data.
func fillBuf(r io.Reader, b []byte) (int, error) {
	n := 0
	for n < len(b) {
		k, err := r.Read(b[n:])
		n += k
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
