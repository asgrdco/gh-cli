//go:build js && wasm

// Package wasmhttp sends gh's HTTP traffic through the host Fetch API.
//
// net/http on js/wasm uses fetch unless process exists and argv0 has the
// prefix "node", in which case it switches to an in-memory network
// (go.dev/issue/57613). A Cloudflare Worker does not use that name: workerd's
// nodejs process compat sets argv0 to "workerd". This transport does not rely
// on that check. It always calls fetch, and it returns redirects to net/http
// instead of letting fetch follow them.
package wasmhttp

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"syscall/js"
)

func init() {
	http.DefaultTransport = fetchTransport{}
}

// fetchTransport is an http.RoundTripper backed by global fetch.
type fetchTransport struct{}

func (fetchTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	fetch := js.Global().Get("fetch")
	if fetch.IsUndefined() {
		return nil, errors.New("wasmhttp: global fetch is not defined")
	}

	opt := js.Global().Get("Object").New()
	opt.Set("method", req.Method)
	// Workers and Node both accept these. "manual" lets net/http apply its
	// own redirect policy instead of hiding 3xx responses inside fetch.
	opt.Set("redirect", "manual")
	opt.Set("credentials", "omit")

	ac := js.Global().Get("AbortController")
	if !ac.IsUndefined() {
		ac = ac.New()
		opt.Set("signal", ac.Get("signal"))
		done := make(chan struct{})
		defer close(done)
		go func() {
			select {
			case <-req.Context().Done():
				ac.Call("abort")
			case <-done:
			}
		}()
	}

	headers := js.Global().Get("Headers").New()
	for key, values := range req.Header {
		for _, value := range values {
			headers.Call("append", key, value)
		}
	}
	opt.Set("headers", headers)

	if req.Body != nil && req.Method != http.MethodGet && req.Method != http.MethodHead {
		body, err := io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(body) > 0 {
			buf := js.Global().Get("Uint8Array").New(len(body))
			js.CopyBytesToJS(buf, body)
			opt.Set("body", buf)
		}
	}

	promise := fetch.Invoke(req.URL.String(), opt)
	result, err := await(promise)
	if err != nil {
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		return nil, err
	}

	status := result.Get("status").Int()
	header := http.Header{}
	forEach := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) >= 2 {
			header.Add(args[1].String(), args[0].String())
		}
		return nil
	})
	result.Get("headers").Call("forEach", forEach)
	forEach.Release()

	var payload []byte
	// A manual redirect may be opaque in a browser (type "opaqueredirect")
	// and expose no body. Workers and Node return the real 3xx response.
	if result.Get("type").String() != "opaqueredirect" {
		ab, err := await(result.Call("arrayBuffer"))
		if err != nil {
			return nil, err
		}
		view := js.Global().Get("Uint8Array").New(ab)
		payload = make([]byte, view.Length())
		js.CopyBytesToGo(payload, view)
	}

	return &http.Response{
		Status:        fmt.Sprintf("%d %s", status, result.Get("statusText").String()),
		StatusCode:    status,
		Header:        header,
		Body:          io.NopCloser(bytes.NewReader(payload)),
		ContentLength: int64(len(payload)),
		Request:       req,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
	}, nil
}

func await(promise js.Value) (js.Value, error) {
	okCh := make(chan js.Value, 1)
	errCh := make(chan error, 1)
	then := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			okCh <- args[0]
		} else {
			okCh <- js.Undefined()
		}
		return nil
	})
	defer then.Release()
	catch := js.FuncOf(func(this js.Value, args []js.Value) any {
		msg := "fetch failed"
		if len(args) > 0 && !args[0].IsUndefined() && !args[0].IsNull() {
			msg = args[0].Call("toString").String()
		}
		errCh <- errors.New(msg)
		return nil
	})
	defer catch.Release()
	promise.Call("then", then).Call("catch", catch)
	select {
	case v := <-okCh:
		return v, nil
	case err := <-errCh:
		return js.Undefined(), err
	}
}
