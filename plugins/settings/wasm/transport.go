package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

// hostTransport 把标准库的 HTTP 请求转给宿主的 net.fetch 执行。
// wasm 里没有网络能力，所有请求都经宿主代发，并受 net:<host> 权限约束。
type hostTransport struct{}

func (hostTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		b, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return nil, err
		}
		body = b
	}
	headers := map[string]string{}
	for k, v := range req.Header {
		if len(v) > 0 {
			headers[k] = strings.Join(v, ", ")
		}
	}
	// S3 签名使用的 Host 就是 URL 的主机，宿主按 URL 发出请求即可保持一致；
	// 这里不转发 Host 头（Go 客户端会忽略请求头里的 Host）。
	delete(headers, "Host")

	var out struct {
		StatusCode int               `json:"statusCode"`
		Status     string            `json:"status"`
		Headers    map[string]string `json:"headers"`
		BodyBase64 string            `json:"bodyBase64"`
	}
	err := wasmrt.Call("net.fetch", map[string]any{
		"url":        req.URL.String(),
		"method":     req.Method,
		"headers":    headers,
		"bodyBase64": base64.StdEncoding.EncodeToString(body),
	}, &out)
	if err != nil {
		if wasmrt.IsPermissionDenied(err) {
			return nil, fmt.Errorf("没有访问网络的权限: %w", err)
		}
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(out.BodyBase64)
	if err != nil {
		return nil, fmt.Errorf("宿主返回的响应体无效: %w", err)
	}
	h := http.Header{}
	for k, v := range out.Headers {
		h.Set(k, v)
	}
	return &http.Response{
		StatusCode:    out.StatusCode,
		Status:        out.Status,
		Header:        h,
		Body:          io.NopCloser(bytes.NewReader(data)),
		ContentLength: int64(len(data)),
		Request:       req,
		Proto:         "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
	}, nil
}
