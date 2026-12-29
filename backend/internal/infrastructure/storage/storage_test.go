package storage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_Local_PutGetDelete(t *testing.T) {
	ctx := context.Background()
	// A directory that does not exist yet is created by the first upload.
	files := NewLocal(t.TempDir() + "/nested/uploads")

	require.NoError(t, files.Put(ctx, "a.png", "image/png", []byte("data")))

	data, err := files.Get(ctx, "a.png")
	require.NoError(t, err)
	require.Equal(t, []byte("data"), data)

	require.NoError(t, files.Delete(ctx, "a.png"))
	require.NoError(t, files.Delete(ctx, "a.png"))

	_, err = files.Get(ctx, "a.png")
	require.ErrorIs(t, err, ErrNotExist)
}

func Test_Local_RejectsPaths(t *testing.T) {
	files := NewLocal(t.TempDir())
	for _, key := range []string{"", "../x", "a/b", `a\b`, ".hidden"} {
		require.Error(t, files.Put(context.Background(), key, "image/png", []byte("x")), key)
		_, err := files.Get(context.Background(), key)
		require.ErrorIs(t, err, ErrNotExist, key)
	}
}

func Test_NewS3_Validates(t *testing.T) {
	_, err := NewS3(S3Options{})
	require.ErrorContains(t, err, "bucket")

	_, err = NewS3(S3Options{Bucket: "b", Endpoint: "ftp://example.com"})
	require.ErrorContains(t, err, "endpoint")

	_, err = NewS3(S3Options{Bucket: "b", Endpoint: "http://localhost:9000", UsePathStyle: true})
	require.NoError(t, err)
}

// fakeS3 answers the three object calls the storage makes, with path style addresses.
func fakeS3(t *testing.T) (*httptest.Server, map[string]string) {
	t.Helper()
	var mu sync.Mutex
	objects := map[string]string{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		body, found := objects[r.URL.Path]
		switch {
		case r.Method == http.MethodPut:
			data, _ := io.ReadAll(r.Body)
			objects[r.URL.Path] = string(data)
			w.Header().Set("ETag", `"etag"`)
		case r.Method == http.MethodDelete:
			delete(objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		case !found:
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<Error><Code>NoSuchKey</Code><Message>gone</Message></Error>`))
		default:
			w.Header().Set("ETag", `"etag"`)
			w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(body))
			}
		}
	}))
	t.Cleanup(server.Close)
	return server, objects
}

func Test_S3_PutGetDelete(t *testing.T) {
	ctx := context.Background()
	server, objects := fakeS3(t)

	files, err := NewS3(S3Options{
		Endpoint: server.URL, Region: "us-east-1", Bucket: "bucket", Prefix: "linkshelf/",
		AccessKeyId: "key", SecretAccessKey: "secret", UsePathStyle: true,
	})
	require.NoError(t, err)

	require.NoError(t, files.Put(ctx, "a.png", "image/png", []byte("data")))
	// Plain HTTP uploads are chunk signed, so the stored body wraps the data.
	require.Contains(t, objects["/bucket/linkshelf/a.png"], "data")

	objects["/bucket/linkshelf/a.png"] = "data"
	data, err := files.Get(ctx, "a.png")
	require.NoError(t, err)
	require.Equal(t, []byte("data"), data)

	require.NoError(t, files.Delete(ctx, "a.png"))
	require.Empty(t, objects)

	_, err = files.Get(ctx, "a.png")
	require.ErrorIs(t, err, ErrNotExist)
}
