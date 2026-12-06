package cherysdk

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

func compact(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}
func decode(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(v); err != nil {
		return err
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}
func cbcEncrypt(data, key, iv []byte) ([]byte, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("IV must be 16 bytes")
	}
	pad := aes.BlockSize - len(data)%aes.BlockSize
	out := append(append([]byte{}, data...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	cipher.NewCBCEncrypter(b, iv).CryptBlocks(out, out)
	return out, nil
}
func appEncrypt(text string, key, iv []byte) (string, error) {
	if iv == nil {
		iv = make([]byte, 16)
		if _, err := rand.Read(iv); err != nil {
			return "", err
		}
	}
	body, err := cbcEncrypt([]byte(text), key, iv)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(base64.StdEncoding.EncodeToString(append(append([]byte{}, iv...), body...)), "+", "-"), nil
}
func passwordEncrypt(password, key, iv string) (string, error) {
	b, err := cbcEncrypt([]byte(password+"|"+key), []byte(key), []byte(iv))
	return base64.StdEncoding.EncodeToString(b), err
}
func primitive(v any) (string, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	b, err := compact(v)
	return string(b), err
}
func canonical(body map[string]any) (string, error) {
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out string
	for _, k := range keys {
		out += k + "="
		switch x := body[k].(type) {
		case map[string]any:
			s, err := canonical(x)
			if err != nil {
				return "", err
			}
			out += s
		case []any:
			for _, v := range x {
				if m, ok := v.(map[string]any); ok {
					s, err := canonical(m)
					if err != nil {
						return "", err
					}
					out += s
					out = strings.TrimSuffix(out, "&")
				} else {
					if _, nested := v.([]any); nested {
						return "", fmt.Errorf("nested arrays unsupported")
					}
					s, err := primitive(v)
					if err != nil {
						return "", err
					}
					out += s
				}
			}
		default:
			s, err := primitive(x)
			if err != nil {
				return "", err
			}
			out += s
		}
		out += "&"
	}
	return out, nil
}
func sign(body map[string]any, secret, nonce, ts, brand string) (string, error) {
	s, err := canonical(body)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(s + "secretKey=" + secret + "&nonce=" + nonce + "&timestamp=" + ts + "&x-App-Id=" + brand))
	return strings.ToUpper(base64.StdEncoding.EncodeToString(mac.Sum(nil))), nil
}
func nonce() (string, error) {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var out strings.Builder
	for out.Len() < 32 {
		b := make([]byte, 48)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		for _, v := range b {
			if v < 248 {
				out.WriteByte(chars[int(v)%len(chars)])
				if out.Len() == 32 {
					break
				}
			}
		}
	}
	return out.String(), nil
}
