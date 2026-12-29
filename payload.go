package httpclient

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

// Gzip compresses outgoing bodies. In-memory payloads remain replayable.
// @group Request data
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("POST", "/events", httpclienttest.Response{StatusCode: http.StatusAccepted})
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	_, err := client.Gzip().Post[string](context.Background(), "/events", map[string]string{"state": "paid"})
//	if err != nil { return err }
//	fmt.Println(transport.Requests()[0].Header.Get("Content-Encoding"))
//	// gzip
func (c Client) Gzip() *Client {
	c.gzip = true
	return &c
}

// File streams a local file as a multipart field. Repeat for multiple files.
// Use Form for additional fields. File uploads are one-shot.
// @group Request data
func (c Client) File(field, path string) *Client {
	c.files = append(slices.Clip(c.files), pair{field, path})
	return &c
}

// payload preserves net/http's replay support without buffering arbitrary streams.
func (c *Client) payload(value any) (io.Reader, string, error) {
	if len(c.files) > 0 {
		fields, ok := value.(url.Values)
		if value != nil && !ok {
			return nil, "", errors.New("httpclient: use Form with multipart files")
		}
		return c.multipart(fields)
	}
	r, media, err := encodeBody(value)
	if err != nil || r == nil || !c.gzip {
		return r, media, err
	}
	switch r.(type) {
	case *bytes.Reader, *strings.Reader, *bytes.Buffer:
		var buf bytes.Buffer
		err := compress(&buf, r)
		return bytes.NewReader(buf.Bytes()), media, err
	}
	reader, writer := io.Pipe()
	go func() { writer.CloseWithError(compress(writer, r)) }()
	return newUploadBody(reader, r), media, nil
}

// uploadBody tracks EOF because transports can return a response before finishing a write.
type uploadBody struct {
	reader   io.Reader
	close    func() error
	complete atomic.Bool
	readErr  atomic.Pointer[error]
}

// newUploadBody allows the client and transport to interrupt a pending upload safely.
func newUploadBody(reader *io.PipeReader, source io.Reader) *uploadBody {
	return &uploadBody{reader: reader, close: sync.OnceValue(func() error {
		err := reader.Close()
		if closer, ok := source.(io.Closer); ok {
			return errors.Join(err, closer.Close())
		}
		return err
	})}
}

// Read counts only a clean end of the stream as a completed upload.
func (b *uploadBody) Read(p []byte) (int, error) {
	n, err := b.reader.Read(p)
	if err == io.EOF {
		b.complete.Store(true)
	} else if err != nil {
		failure := err
		b.readErr.CompareAndSwap(nil, &failure)
	}
	return n, err
}

// Close releases the pipe and interrupts a blocked read from a closable source.
func (b *uploadBody) Close() error { return b.close() }

// dispatch closes one-shot streams on cancellation. The transport
// can otherwise wait for a pending body read before it calls Close.
func (c *Client) dispatch(req *http.Request) (*http.Response, error) {
	if req.Body == nil || req.Body == http.NoBody || req.GetBody != nil {
		return c.client.Do(req)
	}
	upload, generated := req.Body.(*uploadBody)
	if !generated {
		upload = &uploadBody{reader: req.Body, close: sync.OnceValue(req.Body.Close)}
		req.Body = upload
	}
	ctx := req.Context()
	if c.client.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.client.Timeout)
		defer cancel()
	}
	stop := context.AfterFunc(ctx, func() { upload.Close() })
	defer stop()
	resp, err := c.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return resp, ctx.Err()
		}
		return resp, err
	}
	// A transport can return response headers even after observing a source error.
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if readErr := upload.readErr.Load(); readErr != nil {
			upload.Close()
			resp.Body.Close()
			return nil, *readErr
		}
	}
	if generated && !upload.complete.Load() {
		upload.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			resp.Body.Close()
			return nil, errors.New("httpclient: response arrived before upload completed")
		}
	}
	return resp, nil
}

// compress finishes the gzip trailer only after a successful copy.
func compress(dst io.Writer, src io.Reader) error {
	w := gzip.NewWriter(dst)
	if _, err := io.Copy(w, src); err != nil {
		return err
	}
	return w.Close()
}

// multipart uses backpressure from the transport to bound upload memory.
func (c *Client) multipart(fields url.Values) (io.Reader, string, error) {
	reader, writer := io.Pipe()
	var dst io.Writer = writer
	var z *gzip.Writer
	if c.gzip {
		z = gzip.NewWriter(writer)
		dst = z
	}
	form := multipart.NewWriter(dst)
	media := form.FormDataContentType()
	go func() {
		err := c.writeForm(form, fields)
		if err == nil && z != nil {
			err = z.Close()
		}
		writer.CloseWithError(err)
	}()
	return newUploadBody(reader, nil), media, nil
}

// writeForm closes each file before opening the next one.
func (c *Client) writeForm(form *multipart.Writer, fields url.Values) error {
	for key, values := range fields {
		for _, value := range values {
			if err := form.WriteField(key, value); err != nil {
				return err
			}
		}
	}
	for _, file := range c.files {
		f, err := os.Open(file.value)
		if err != nil {
			return err
		}
		part, err := form.CreateFormFile(file.key, filepath.Base(file.value))
		if err == nil {
			_, err = io.Copy(part, f)
		}
		f.Close()
		if err != nil {
			return err
		}
	}
	return form.Close()
}
