package slit

import (
	"context"
	"io/ioutil"
	"os"
	"testing"
)

func TestNavigateEndBeforeTerminalSizeIsKnown(t *testing.T) {
	file, err := ioutil.TempFile("", "slit")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fetcher := newFetcher(file, ctx)
	v := viewer{fetcher: fetcher, buffer: viewBuffer{fetcher: fetcher}}
	v.info = infobar{
		currentLine:    &v.buffer.originalPos,
		filtersEnabled: &fetcher.filtersEnabled,
		flock:          &fetcher.lock,
	}
	v.resize(0, 0)
	v.navigateEnd()
	if v.buffer.window < 1 {
		t.Fatalf("invalid buffer window %d", v.buffer.window)
	}
}
