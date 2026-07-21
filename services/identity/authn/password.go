package authn

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters follow OWASP password storage guidance.
const (
	argon2Time    = 3
	argon2Memory  = 64 * 1024 // 64 MiB in KiB
	argon2Threads = 4
	argon2KeyLen  = 32
	argon2SaltLen = 16
)

type argon2Params struct {
	memory  uint32
	time    uint32
	threads uint8
}

// HashPassword returns an Argon2id hash for the given password.
func HashPassword(password string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argon2Time,
		argon2Memory,
		argon2Threads,
		argon2KeyLen,
	)

	encoded := fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argon2Memory,
		argon2Time,
		argon2Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)

	return encoded, nil
}

// VerifyPassword checks a password against a stored Argon2id hash.
func VerifyPassword(password, encoded string) (bool, error) {
	if !strings.HasPrefix(encoded, "$argon2id$") {
		return false, nil
	}

	params, salt, hash, err := decodeArgon2Hash(encoded)
	if err != nil {
		return false, err
	}

	other := argon2.IDKey(
		[]byte(password),
		salt,
		params.time,
		params.memory,
		params.threads,
		uint32(len(hash)),
	)

	return subtle.ConstantTimeCompare(hash, other) == 1, nil
}

func decodeArgon2Hash(encoded string) (argon2Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return argon2Params{}, nil, nil, fmt.Errorf("invalid argon2 hash format")
	}
	if parts[2] != "v=19" {
		return argon2Params{}, nil, nil, fmt.Errorf("unsupported argon2 version: %s", parts[2])
	}

	var params argon2Params
	for _, field := range strings.Split(parts[3], ",") {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return argon2Params{}, nil, nil, fmt.Errorf("invalid argon2 parameter: %s", field)
		}

		switch key {
		case "m":
			n, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				return argon2Params{}, nil, nil, fmt.Errorf("parse argon2 parameter %s: %w", key, err)
			}
			params.memory = uint32(n)
		case "t":
			n, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				return argon2Params{}, nil, nil, fmt.Errorf("parse argon2 parameter %s: %w", key, err)
			}
			params.time = uint32(n)
		case "p":
			n, err := strconv.ParseUint(value, 10, 8)
			if err != nil {
				return argon2Params{}, nil, nil, fmt.Errorf("parse argon2 parameter %s: %w", key, err)
			}
			params.threads = uint8(n)
		default:
			return argon2Params{}, nil, nil, fmt.Errorf("unknown argon2 parameter: %s", key)
		}
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return argon2Params{}, nil, nil, fmt.Errorf("decode argon2 salt: %w", err)
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return argon2Params{}, nil, nil, fmt.Errorf("decode argon2 hash: %w", err)
	}

	return params, salt, hash, nil
}
