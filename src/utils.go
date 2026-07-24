package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// KeyGen generates a new RSA key pair with the default key size.
func KeyGen() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}

// KeySave saves the given key to a file.
func KeySave(key io.Reader, filename string) error {
	block, _ := pem.Decode(key)
	if block == nil {
		return fmt.Errorf("failed to decode key")
	}

	return os.WriteFile(filename, block.Bytes, 0600)
}

// KeyLoad loads a key from a file.
func KeyLoad(filename string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var block *pem.Block
	for _, block = range pem.DecodeAll(data) {
		if block.Type == "RSA PRIVATE KEY" {
			break
		}
	}

	if block == nil {
		return nil, fmt.Errorf("failed to find key in file")
	}

	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// JSONMarshal marshals a struct to a JSON string.
func JSONMarshal(v interface{}) (string, error) {
	jsonBytes, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

// StringSliceSplit splits a string into a slice of substrings separated by a delimiter.
func StringSliceSplit(s, delimiter string) []string {
	return strings.Split(s, delimiter)
}

// StringSliceJoin joins a slice of strings into a single string separated by a delimiter.
func StringSliceJoin(ss []string, delimiter string) string {
	return strings.Join(ss, delimiter)
}

// LogFatal logs a fatal error message and exits the program.
func LogFatal(msg string) {
	log.Fatal(msg)
}

// LogError logs an error message.
func LogError(msg string) {
	log.Println(msg)
}