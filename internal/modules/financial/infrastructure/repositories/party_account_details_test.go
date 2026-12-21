package repositories

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// fakeEncryptor "encrypts" by prefixing, so a test can tell encrypted bytes
// from clear ones without keys.
type fakeEncryptor struct{ fail bool }

func (f fakeEncryptor) EncryptToBytes(p string) ([]byte, error) {
	if f.fail {
		return nil, errors.New("no key")
	}
	return []byte("enc:" + p), nil
}
func (f fakeEncryptor) DecryptFromBytes(b []byte) (string, error) {
	return strings.TrimPrefix(string(b), "enc:"), nil
}
func (f fakeEncryptor) GetCurrentKeyVersion() (int, error) { return 3, nil }

func clearMap(t *testing.T, b []byte) map[string]interface{} {
	t.Helper()
	m := map[string]interface{}{}
	require.NoError(t, json.Unmarshal(b, &m))
	return m
}

func TestSplitDetails_EncryptsAccountNumbersAndKeepsTheRest(t *testing.T) {
	r := &PartyAccountRepository{encryptor: fakeEncryptor{}}
	stored, err := r.splitDetails(sharedDomain.JSONRaw(`{"bank_name":"BICICI","account_name":"Kouamé","account_number":"000123456789","iban":"CI93","rib_key":"12","bank_code":"CI006"}`))
	require.NoError(t, err)

	clear := clearMap(t, stored.clear)
	assert.Equal(t, "BICICI", clear["bank_name"])
	assert.Equal(t, "CI006", clear["bank_code"], "bank and branch codes are not secret")
	assert.Equal(t, "6789", clear["account_number_last4"])
	for _, k := range []string{"account_number", "iban", "rib_key"} {
		assert.NotContains(t, clear, k, "%s must not be stored in clear", k)
	}
	assert.True(t, strings.HasPrefix(string(stored.sensitive), "enc:"))
	assert.Contains(t, string(stored.sensitive), "000123456789")
	assert.Equal(t, int32(3), stored.keyVersion.Int32)
	assert.True(t, stored.keyVersion.Valid)
}

func TestSplitDetails_WithoutEncryptorKeepsEverythingInClear(t *testing.T) {
	r := &PartyAccountRepository{}
	stored, err := r.splitDetails(sharedDomain.JSONRaw(`{"account_number":"42","bank_name":"BNI"}`))
	require.NoError(t, err)
	clear := clearMap(t, stored.clear)
	assert.Equal(t, "42", clear["account_number"])
	assert.Nil(t, stored.sensitive)
	assert.False(t, stored.keyVersion.Valid)
}

func TestSplitDetails_MobileMoneyHasNothingToEncrypt(t *testing.T) {
	r := &PartyAccountRepository{encryptor: fakeEncryptor{}}
	stored, err := r.splitDetails(sharedDomain.JSONRaw(`{"provider":"Orange Money","phone":"+2250700000000","account_name":"A"}`))
	require.NoError(t, err)
	assert.Nil(t, stored.sensitive)
	assert.Equal(t, "+2250700000000", clearMap(t, stored.clear)["phone"])
}

func TestSplitDetails_EncryptionFailureStopsTheWrite(t *testing.T) {
	r := &PartyAccountRepository{encryptor: fakeEncryptor{fail: true}}
	_, err := r.splitDetails(sharedDomain.JSONRaw(`{"account_number":"42"}`))
	require.Error(t, err, "never fall back to storing the number in clear")
}

func TestMergeSensitiveDetails_RoundTrip(t *testing.T) {
	r := &PartyAccountRepository{encryptor: fakeEncryptor{}}
	in := sharedDomain.JSONRaw(`{"bank_name":"BICICI","account_number":"000123456789","swift_code":"BICICIAB"}`)
	stored, err := r.splitDetails(in)
	require.NoError(t, err)
	out, err := r.mergeSensitiveDetails(stored.clear, stored.sensitive)
	require.NoError(t, err)
	m := clearMap(t, out)
	assert.Equal(t, "000123456789", m["account_number"])
	assert.Equal(t, "BICICIAB", m["swift_code"])
	assert.Equal(t, "BICICI", m["bank_name"])
}

func TestMergeSensitiveDetails_EncryptedRowWithoutEncryptorFails(t *testing.T) {
	r := &PartyAccountRepository{}
	_, err := r.mergeSensitiveDetails([]byte(`{"bank_name":"BNI"}`), []byte("enc:{}"))
	require.Error(t, err, "an encrypted account must not be returned without its number")
}
