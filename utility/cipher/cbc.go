package cipher

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"errors"
	"fmt"
	"unsafe"
)

type (
	// CBC is a configuration structure for CBC instance
	CBC struct {
		key        string
		blockSize  int
		ciphertext []byte
		_          struct{}
	}
	cbcError string
)

const (
	blockSizeTooSmallError cbcError = "the block size must be bigger than message length"
)

// NewCBC creates a new CBC instance
func NewCBC(key string, blockSize int) (cbc *CBC) {
	return &CBC{
		key:        key,
		blockSize:  blockSize,
		ciphertext: make([]byte, blockSize),
	}
}

// GetBlockSize returns block size
func (c *CBC) GetBlockSize() (blockSize int) {
	return c.blockSize
}

// SetBlockSize can modify block size
func (c *CBC) SetBlockSize(blockSize int) {
	c.blockSize = blockSize
	c.ciphertext = make([]byte, blockSize)
}

// Encrypt returns a message of encryption by Cipher-block chaining
func (c *CBC) Encrypt(message string) (messageEncrypted string, err error) {
	if len(message) > c.blockSize {
		return "", errors.New(string(blockSizeTooSmallError))
	}

	padding := ((c.blockSize - len([]byte(message))) % c.blockSize)
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	bPlaintext := append([]byte(message), padtext...)

	block, err := aes.NewCipher([]byte(c.key))
	if err != nil {
		return "", err
	}

	mode := cipher.NewCBCEncrypter(block, []byte(c.key))
	mode.CryptBlocks(c.ciphertext, []byte(bPlaintext))
	return hex.EncodeToString(c.ciphertext), nil
}

// Decrypt returns a message of decryption by Cipher-block chaining
func (c *CBC) Decrypt(messageEncripted string) (message string, err error) {
	b, err := hex.DecodeString(messageEncripted)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher([]byte(c.key))
	if err != nil {
		return "", err
	}
	if err := c.checkToken(c.ciphertext, b); err != nil {
		return "", err
	}
	mode := cipher.NewCBCDecrypter(block, []byte(c.key))
	mode.CryptBlocks(c.ciphertext, b)
	message = string(c.ciphertext)
	return message, nil
}

func (c *CBC) checkToken(dst, src []byte) (err error) {
	if len(src)%c.blockSize != 0 || len(dst) < len(src) || c.inexactOverlap(dst[:len(src)], src) {
		return fmt.Errorf("crypto/cipher: input not full blocks")
	}
	return nil
}

func (c *CBC) anyOverlap(x, y []byte) bool {
	return len(x) > 0 && len(y) > 0 &&
		uintptr(unsafe.Pointer(&x[0])) <= uintptr(unsafe.Pointer(&y[len(y)-1])) &&
		uintptr(unsafe.Pointer(&y[0])) <= uintptr(unsafe.Pointer(&x[len(x)-1]))
}

func (c *CBC) inexactOverlap(x, y []byte) bool {
	if len(x) == 0 || len(y) == 0 || &x[0] == &y[0] {
		return false
	}
	return c.anyOverlap(x, y)
}
