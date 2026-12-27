package storage

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// Vault can hold any JSON value under a key. A key that isn't a string must
// not hide the other keys of its secret, or stop the scan of the backend.
func TestVaultGetAcceptsValuesThatAreNotStrings(t *testing.T) {
	const values = `{
		"cert": "a certificate",
		"path_style": true,
		"port": 9000,
		"big": 12345678901234567890,
		"nothing": null,
		"tls": {"cert": "a nested certificate"},
		"hosts": ["a", "b"]
	}`
	want := map[string]string{
		"cert":       "a certificate",
		"path_style": "true",
		"port":       "9000",
		"big":        "12345678901234567890",
		"nothing":    "",
		"tls":        `{"cert": "a nested certificate"}`,
		"hosts":      `["a", "b"]`,
	}

	for name, body := range map[string]string{
		"1": fmt.Sprintf(`{"data": %s}`, values),
		"2": fmt.Sprintf(`{"data": {"data": %s, "metadata": {"version": 1}}}`, values),
	} {
		t.Run("KV v"+name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/v1/auth/token/lookup-self":
					fmt.Fprint(w, `{"data": {"ttl": 0, "expire_time": null}}`)
				case "/v1/sys/internal/ui/mounts":
					fmt.Fprintf(w, `{"data": {"secret": {"secret/": {"type": "kv", "options": {"version": %q}}}}}`, name)
				case "/v1/secret/app", "/v1/secret/data/app":
					fmt.Fprint(w, body)
				default:
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprint(w, `{"errors": []}`)
				}
			}))
			defer server.Close()

			conf := VaultConfig{Address: server.URL}
			conf.Auth.Token = "a token"
			accessor, _, err := newVaultAccessor(conf)
			if err != nil {
				t.Fatal(err)
			}

			got, err := accessor.Get("secret/app")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("\n got %q\nwant %q", got, want)
			}
		})
	}
}
