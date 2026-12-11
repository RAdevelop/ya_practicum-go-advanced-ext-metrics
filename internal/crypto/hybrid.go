package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
)

// Формат: [2 байта BE: len(encKey)][encKey RSA-OAEP][12 байт nonce][AES-GCM ciphertext+tag]

// Encrypt шифрует plaintext гибридно: случайный AES-256 ключ шифруется RSA-OAEP,
// тело — AES-GCM этим ключом.
func Encrypt(pub *rsa.PublicKey, plaintext []byte) ([]byte, error) {
	aesKey := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, aesKey); err != nil {
		return nil, fmt.Errorf("gen aes key: %w", err)
	}

	encKey, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, aesKey, nil)
	if err != nil {
		return nil, fmt.Errorf("rsa encrypt key: %w", err)
	}
	if len(encKey) > 0xFFFF {
		return nil, fmt.Errorf("encrypted key too long: %d", len(encKey))
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, fmt.Errorf("aes: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("gen nonce: %w", err)
	}
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	out := make([]byte, 2+len(encKey)+len(nonce)+len(ciphertext))
	binary.BigEndian.PutUint16(out[0:2], uint16(len(encKey)))
	copy(out[2:], encKey)
	copy(out[2+len(encKey):], nonce)
	copy(out[2+len(encKey)+len(nonce):], ciphertext)
	return out, nil
}

// Decrypt расшифровывает формат, произведённый Encrypt.
func Decrypt(priv *rsa.PrivateKey, data []byte) ([]byte, error) {
	if len(data) < 2 {
		return nil, fmt.Errorf("ciphertext too short")
	}
	keyLen := int(binary.BigEndian.Uint16(data[0:2]))
	rest := data[2:]
	if len(rest) < keyLen {
		return nil, fmt.Errorf("ciphertext truncated (key)")
	}
	encKey := rest[:keyLen]
	rest = rest[keyLen:]

	aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, encKey, nil)
	if err != nil {
		return nil, fmt.Errorf("rsa decrypt key: %w", err)
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, fmt.Errorf("aes: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm: %w", err)
	}
	if len(rest) < gcm.NonceSize() {
		return nil, fmt.Errorf("ciphertext truncated (nonce)")
	}
	nonce := rest[:gcm.NonceSize()]
	ciphertext := rest[gcm.NonceSize():]

	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("gcm open: %w", err)
	}
	return plain, nil
}
