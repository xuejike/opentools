package remote

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	xwebdav "golang.org/x/net/webdav"

	"github.com/xuejike/opentools/plugins/settings/syncer"
)

// 用真实的 WebDAV 服务端实现（x/net/webdav）验证适配器，带 Basic 认证。
func newDAVServer(t *testing.T) *httptest.Server {
	t.Helper()
	h := &xwebdav.Handler{FileSystem: xwebdav.NewMemFS(), LockSystem: xwebdav.NewMemLS()}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "alice" || p != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// fakeS3 是只实现 PUT/GET/ListObjectsV2 的对象存储（不校验签名，只检查签名头存在）。
type fakeS3 struct {
	mu   sync.Mutex
	objs map[string][]byte
}

func newS3Server(t *testing.T) *httptest.Server {
	t.Helper()
	f := &fakeS3{objs: map[string][]byte{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/"), "/", 2) // bucket/key
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case r.Method == http.MethodPut && len(parts) == 2:
			b, _ := io.ReadAll(r.Body)
			f.objs[parts[1]] = b
		case r.Method == http.MethodGet && len(parts) == 2 && parts[1] != "":
			b, ok := f.objs[parts[1]]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Write(b)
		case r.Method == http.MethodGet:
			prefix := r.URL.Query().Get("prefix")
			type content struct {
				Key          string    `xml:"Key"`
				LastModified time.Time `xml:"LastModified"`
				Size         int64     `xml:"Size"`
			}
			var res struct {
				XMLName  xml.Name  `xml:"ListBucketResult"`
				Contents []content `xml:"Contents"`
			}
			keys := make([]string, 0)
			for k := range f.objs {
				if strings.HasPrefix(k, prefix) {
					keys = append(keys, k)
				}
			}
			sort.Strings(keys)
			for _, k := range keys {
				res.Contents = append(res.Contents, content{Key: k, LastModified: time.Now(), Size: int64(len(f.objs[k]))})
			}
			xml.NewEncoder(w).Encode(res)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func exercise(t *testing.T, r syncer.Remote) {
	t.Helper()
	ctx := context.Background()
	if err := r.Probe(ctx); err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if _, err := r.Get(ctx, "meta.json"); !errors.Is(err, syncer.ErrNotFound) {
		t.Fatalf("不存在的对象应返回 ErrNotFound: %v", err)
	}
	if got, err := r.List(ctx, "devices/"); err != nil || len(got) != 0 {
		t.Fatalf("空目录 List = %v, %v", got, err)
	}
	bin := []byte{0, 1, 2, 0xFF, 0xFE} // 二进制内容必须原样往返
	for _, k := range []string{"meta.json", "devices/A.bin", "devices/B.bin"} {
		if err := r.Put(ctx, k, bin); err != nil {
			t.Fatalf("Put %s: %v", k, err)
		}
	}
	if err := r.Put(ctx, "devices/A.bin", []byte("v2")); err != nil { // 覆盖写
		t.Fatal(err)
	}
	got, err := r.Get(ctx, "devices/A.bin")
	if err != nil || string(got) != "v2" {
		t.Errorf("覆盖后 Get = %q, %v", got, err)
	}
	if got, _ := r.Get(ctx, "devices/B.bin"); string(got) != string(bin) {
		t.Errorf("二进制往返失败: %v", got)
	}
	list, err := r.List(ctx, "devices/")
	sort.Strings(list)
	if err != nil || strings.Join(list, ",") != "devices/A.bin,devices/B.bin" {
		t.Errorf("List = %v, %v", list, err)
	}
}

func TestWebDAVRemote(t *testing.T) {
	srv := newDAVServer(t)
	r, err := New(Config{Backend: "webdav", URL: srv.URL, Username: "alice", Password: "secret"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	exercise(t, r)
}

func TestWebDAVWrongPassword(t *testing.T) {
	srv := newDAVServer(t)
	r, _ := New(Config{Backend: "webdav", URL: srv.URL, Username: "alice", Password: "nope"}, srv.Client())
	if err := r.Probe(context.Background()); err == nil {
		t.Error("错误密码应探测失败")
	}
}

func TestS3Remote(t *testing.T) {
	srv := newS3Server(t)
	r, err := New(Config{Backend: "s3", Endpoint: srv.URL, Bucket: "b", AccessKey: "ak", SecretKey: "sk"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	exercise(t, r)
}

// 端到端：两台设备经真实 WebDAV 服务端同步。
func TestSyncOverWebDAV(t *testing.T) {
	srv := newDAVServer(t)
	cfg := Config{Backend: "webdav", URL: srv.URL, Username: "alice", Password: "secret"}
	mk := func(dev string, data map[string]string) (*syncer.Engine, *mapLocal) {
		r, _ := New(cfg, srv.Client())
		l := &mapLocal{m: map[string]json.RawMessage{}}
		for k, v := range data {
			l.m[k] = json.RawMessage(v)
		}
		return &syncer.Engine{Remote: r, Local: l, Device: dev, Passphrase: "pw", KDF: syncer.KDF{Memory: 64, Time: 1, Par: 1}}, l
	}
	a, _ := mk("A", map[string]string{"s/theme": `"dark"`})
	b, lb := mk("B", nil)
	ctx := context.Background()
	if _, err := a.Sync(ctx, syncer.NewState()); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Sync(ctx, syncer.NewState()); err != nil {
		t.Fatal(err)
	}
	if string(lb.m["s/theme"]) != `"dark"` {
		t.Errorf("B 未收到数据: %v", lb.m)
	}
}

func TestValidate(t *testing.T) {
	bad := []Config{
		{Backend: "webdav", URL: "dav.example.com", Username: "u", Password: "p"},
		{Backend: "webdav", URL: "https://x"},
		{Backend: "s3", Endpoint: "https://s3"},
		{Backend: "ftp"},
	}
	for _, c := range bad {
		if c.Validate() == nil {
			t.Errorf("应校验失败: %+v", c)
		}
	}
	if (Config{Backend: "webdav", URL: "https://dav.jianguoyun.com/dav/"}).Host() != "dav.jianguoyun.com" {
		t.Error("Host 解析错误")
	}
}

type mapLocal struct{ m map[string]json.RawMessage }

func (l *mapLocal) Scan() (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for k, v := range l.m {
		out[k] = v
	}
	return out, nil
}
func (l *mapLocal) Apply(k string, v json.RawMessage, del bool) error {
	if del {
		delete(l.m, k)
	} else {
		l.m[k] = v
	}
	return nil
}
