package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/cloudfoundry-community/doomsday/storage"
	yaml "go.yaml.in/yaml/v3"
)

type fakeBackend map[string]map[string]string

func (f fakeBackend) Get(path string) (map[string]string, error) { return f[path], nil }

func (f fakeBackend) Authenticate(interface{}) (time.Duration, interface{}, error) {
	return storage.TTLInfinite, nil, nil
}

func (f fakeBackend) List() (storage.PathList, error) {
	var paths storage.PathList
	for path := range f {
		paths = append(paths, path)
	}
	return paths, nil
}

func testCert(t *testing.T, name string) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: name},
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// A secret can hold a whole YAML or JSON document, and we report every
// certificate inside it with its place in the document.
func TestPopulateFindsCertsNestedInDocuments(t *testing.T) {
	doc := map[string]interface{}{
		"tls":  map[string]interface{}{"cert": testCert(t, "in a map")},
		"list": []interface{}{map[string]interface{}{"ca": testCert(t, "in a list")}},
		"port": 443,
	}
	asYAML, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	asJSON, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	intKey, err := yaml.Marshal(map[interface{}]interface{}{
		1: testCert(t, "under a number"), true: testCert(t, "under a bool"),
	})
	if err != nil {
		t.Fatal(err)
	}

	core := &Core{Name: "fake", Backend: fakeBackend{"secret/app": {
		"plain":  testCert(t, "plain"),
		"yaml":   string(asYAML),
		"json":   string(asJSON),
		"intkey": string(intKey),
	}}}
	if _, err := core.Populate(); err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, cert := range core.Cache().Map() {
		for _, path := range cert.Paths {
			got = append(got, path.Location)
		}
	}
	sort.Strings(got)
	want := []string{
		"secret/app:intkey:1", "secret/app:intkey:true",
		"secret/app:json:list.0.ca", "secret/app:json:tls.cert",
		"secret/app:plain",
		"secret/app:yaml:list.0.ca", "secret/app:yaml:tls.cert",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("locations\n got %q\nwant %q", got, want)
	}
}
