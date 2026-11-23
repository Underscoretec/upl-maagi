package modules

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"

	"maagi/internal/shared/infrastructure/encryption"
)

// At-rest encryption for imported files (#504). The fileServiceAdapter stores
// each blob self-describing: a magic prefix + a length-prefixed JSON metadata
// header (IV/key version) + ciphertext, so GetFileReader can decrypt without a
// separate metadata store, and legacy plaintext files (no magic) are returned
// untouched. Split out of import.go to keep that file under the WS-C size ratchet.

// importEncHeaderMagic marks an encrypted import blob. Bump the trailing digit if
// the on-disk format ever changes.
var importEncHeaderMagic = []byte("MAAGIENC1")

// encryptContent wraps plaintext as [magic][uint32 metaLen][metaJSON][ciphertext].
// No-op passthrough when no encryptor is wired.
func (a *fileServiceAdapter) encryptContent(ctx context.Context, content []byte) ([]byte, error) {
	if a.encryptor == nil {
		return content, nil
	}
	var cipherBuf bytes.Buffer
	meta, _, err := a.encryptor.EncryptToWriter(ctx, bytes.NewReader(content), &cipherBuf, int64(len(content)))
	if err != nil {
		return nil, fmt.Errorf("encrypt import file: %w", err)
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return nil, fmt.Errorf("marshal encryption metadata: %w", err)
	}
	var out bytes.Buffer
	out.Write(importEncHeaderMagic)
	_ = binary.Write(&out, binary.BigEndian, uint32(len(metaJSON)))
	out.Write(metaJSON)
	out.Write(cipherBuf.Bytes())
	return out.Bytes(), nil
}

// decryptReader decrypts a stored blob when it carries the magic prefix; a blob
// without it (legacy plaintext, or encryptor unwired) is returned unchanged.
func (a *fileServiceAdapter) decryptReader(ctx context.Context, r io.ReadCloser) (io.ReadCloser, error) {
	data, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil {
		return nil, fmt.Errorf("read stored file: %w", err)
	}
	m := len(importEncHeaderMagic)
	if a.encryptor == nil || len(data) < m+4 || !bytes.Equal(data[:m], importEncHeaderMagic) {
		return io.NopCloser(bytes.NewReader(data)), nil // legacy plaintext / unwired
	}
	metaLen := binary.BigEndian.Uint32(data[m : m+4])
	off := m + 4
	if len(data) < off+int(metaLen) {
		return nil, fmt.Errorf("corrupt encrypted import blob: truncated metadata")
	}
	var meta encryption.DocumentEncryptionMetadata
	if err := json.Unmarshal(data[off:off+int(metaLen)], &meta); err != nil {
		return nil, fmt.Errorf("decode encryption metadata: %w", err)
	}
	var plainBuf bytes.Buffer
	if _, err := a.encryptor.DecryptToWriter(ctx, bytes.NewReader(data[off+int(metaLen):]), &plainBuf, &meta); err != nil {
		return nil, fmt.Errorf("decrypt import file: %w", err)
	}
	return io.NopCloser(&plainBuf), nil
}
