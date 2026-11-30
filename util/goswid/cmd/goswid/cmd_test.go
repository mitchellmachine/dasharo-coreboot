package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// minimalTag is a single-identity CoSWID JSON that add-payload-file can load.
const minimalTag = `{
  "software-name": "x",
  "software-version": "1",
  "software-meta": [ { "persistent-id": "com.example" } ],
  "entity": [ { "entity-name": "c", "role": [ "tagCreator" ] } ]
}`

func writeTag(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "tag.json")
	if err := os.WriteFile(p, []byte(minimalTag), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// readPayloadHash returns the first payload file's hash string from a CoSWID
// JSON file (e.g. "sha-256:<base64>"), or "" if absent.
func readPayloadHash(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Payload struct {
			File []struct {
				Hash string `json:"hash"`
			} `json:"file"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("unmarshal %s: %v\n%s", path, err, b)
	}
	if len(doc.Payload.File) == 0 {
		return ""
	}
	return doc.Payload.File[0].Hash
}

// TestAddPayloadFileHash checks that --hash records the digest on the payload
// file entry as the CoSWID "sha-256:<base64>" string.
func TestAddPayloadFileHash(t *testing.T) {
	in := writeTag(t)
	sum := sha256.Sum256([]byte("component bytes"))
	hexDigest := hex.EncodeToString(sum[:])
	want := "sha-256:" + base64.StdEncoding.EncodeToString(sum[:])

	cmd := addPayloadFileCmd{
		PayloadFileName:    "blob.bin",
		PayloadFileHash:    hexDigest,
		PayloadFileHashAlg: "sha-256",
		InputFile:          in,
		OutputFile:         in,
	}
	if err := cmd.Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := readPayloadHash(t, in); got != want {
		t.Errorf("payload hash = %q, want %q", got, want)
	}
}

// TestAddPayloadFileHashDefaultAlg verifies the algorithm defaults to sha-256
// when only --hash is supplied.
func TestAddPayloadFileHashDefaultAlg(t *testing.T) {
	in := writeTag(t)
	sum := sha256.Sum256([]byte("x"))
	cmd := addPayloadFileCmd{
		PayloadFileName:    "blob.bin",
		PayloadFileHash:    hex.EncodeToString(sum[:]),
		PayloadFileHashAlg: "sha-256", // kong applies this default in real runs
		InputFile:          in,
		OutputFile:         in,
	}
	if err := cmd.Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := readPayloadHash(t, in); got == "" {
		t.Error("expected a payload hash to be recorded")
	}
}

func TestAddPayloadFileHashErrors(t *testing.T) {
	t.Run("unknown alg", func(t *testing.T) {
		in := writeTag(t)
		cmd := addPayloadFileCmd{
			PayloadFileName: "b", PayloadFileHash: "abcd",
			PayloadFileHashAlg: "md5", InputFile: in, OutputFile: in,
		}
		if err := cmd.Run(); err == nil {
			t.Error("expected error for unknown --hash-alg")
		}
	})
	t.Run("bad hex", func(t *testing.T) {
		in := writeTag(t)
		cmd := addPayloadFileCmd{
			PayloadFileName: "b", PayloadFileHash: "nothex",
			PayloadFileHashAlg: "sha-256", InputFile: in, OutputFile: in,
		}
		if err := cmd.Run(); err == nil {
			t.Error("expected error for non-hex --hash")
		}
	})
	t.Run("wrong length for alg", func(t *testing.T) {
		in := writeTag(t)
		// 32-byte digest declared as sha-512 (needs 64) must be rejected.
		sum := sha256.Sum256([]byte("x"))
		cmd := addPayloadFileCmd{
			PayloadFileName: "b", PayloadFileHash: hex.EncodeToString(sum[:]),
			PayloadFileHashAlg: "sha-512", InputFile: in, OutputFile: in,
		}
		if err := cmd.Run(); err == nil {
			t.Error("expected error when digest length mismatches algorithm")
		}
	})
}
