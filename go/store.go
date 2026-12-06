package cherysdk

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
)

type Store interface {
	Load() (*Session, error)
	Save(Session) error
	Clear() error
}
type MemoryStore struct{ session *Session }

func (s *MemoryStore) Load() (*Session, error) {
	if s.session == nil {
		return nil, nil
	}
	b, e := compact(s.session)
	if e != nil {
		return nil, e
	}
	var out Session
	e = decode(b, &out)
	return &out, e
}
func (s *MemoryStore) Save(v Session) error {
	v = cleanSession(v)
	b, e := compact(v)
	if e != nil {
		return e
	}
	var out Session
	if e = decode(b, &out); e != nil {
		return e
	}
	s.session = &out
	return nil
}
func (s *MemoryStore) Clear() error { s.session = nil; return nil }

var cacheMagic = []byte("CHERYG1\x00")

type EncryptedFileStore struct {
	Path string
	key  []byte
}

func (s *EncryptedFileStore) String() string   { return "EncryptedFileStore([redacted])" }
func (s *EncryptedFileStore) GoString() string { return s.String() }
func NewEncryptedFileStore(path string, key []byte) (*EncryptedFileStore, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("session key must be exactly 32 bytes")
	}
	return &EncryptedFileStore{Path: path, key: append([]byte{}, key...)}, nil
}
func GenerateSessionKey() ([]byte, error) {
	out := make([]byte, 32)
	_, e := rand.Read(out)
	return out, e
}
func (s *EncryptedFileStore) gcm() (cipher.AEAD, error) {
	b, e := aes.NewCipher(s.key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(b)
}
func (s *EncryptedFileStore) Load() (*Session, error) {
	raw, e := os.ReadFile(s.Path)
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, fmt.Errorf("cannot read session file")
	}
	if len(raw) < 36 || !bytes.HasPrefix(raw, cacheMagic) {
		return nil, fmt.Errorf("invalid session file")
	}
	g, e := s.gcm()
	if e != nil {
		return nil, e
	}
	body, e := g.Open(nil, raw[8:20], raw[20:], cacheMagic)
	if e != nil {
		return nil, fmt.Errorf("wrong session key or modified cache")
	}
	var out Session
	if e = decode(body, &out); e != nil || out.Version != 1 {
		return nil, fmt.Errorf("invalid session format")
	}
	return &out, nil
}
func (s *EncryptedFileStore) Save(v Session) error {
	v = cleanSession(v)
	body, e := compact(v)
	if e != nil {
		return e
	}
	g, e := s.gcm()
	if e != nil {
		return e
	}
	n := make([]byte, g.NonceSize())
	if _, e = rand.Read(n); e != nil {
		return e
	}
	raw := append(append(append([]byte{}, cacheMagic...), n...), g.Seal(nil, n, body, cacheMagic)...)
	dir := filepath.Dir(s.Path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return fmt.Errorf("cannot create session directory")
	}
	f, e := os.CreateTemp(dir, ".chery-session-")
	if e != nil {
		return fmt.Errorf("cannot create session file")
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(raw); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		return fmt.Errorf("cannot write session file")
	}
	if e = os.Rename(f.Name(), s.Path); e != nil {
		return fmt.Errorf("cannot replace session file")
	}
	return nil
}
func (s *EncryptedFileStore) Clear() error {
	e := os.Remove(s.Path)
	if os.IsNotExist(e) {
		return nil
	}
	return e
}
