package llm

import "io"

func readAll(r io.Reader, max int64) ([]byte, error) {
	if max <= 0 {
		max = 1 << 20
	}
	return io.ReadAll(io.LimitReader(r, max))
}

type byteReader struct{ r interface{ Read(p []byte) (int, error) } }

func (br *byteReader) Read(p []byte) (int, error) { return br.r.Read(p) }

func newReader(r interface{ Read(p []byte) (int, error) }) io.Reader {
	if rr, ok := r.(io.Reader); ok {
		return rr
	}
	return &byteReader{r: r}
}
