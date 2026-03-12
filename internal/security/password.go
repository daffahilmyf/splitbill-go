package security

import (
    "crypto/rand"
    "crypto/subtle"
    "encoding/base64"
    "fmt"
    "strings"

    "golang.org/x/crypto/argon2"
)

type ArgonParams struct {
    Time    uint32
    Memory  uint32
    Threads uint8
    KeyLen  uint32
    SaltLen uint32
}

var DefaultArgonParams = ArgonParams{
    Time:    1,
    Memory:  64 * 1024,
    Threads: 4,
    KeyLen:  32,
    SaltLen: 16,
}

func HashPassword(password string, params ArgonParams) (string, error) {
    salt := make([]byte, params.SaltLen)
    if _, err := rand.Read(salt); err != nil {
        return "", fmt.Errorf("read salt: %w", err)
    }

    hash := argon2.IDKey([]byte(password), salt, params.Time, params.Memory, params.Threads, params.KeyLen)

    b64Salt := base64.RawStdEncoding.EncodeToString(salt)
    b64Hash := base64.RawStdEncoding.EncodeToString(hash)

    encoded := fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", params.Memory, params.Time, params.Threads, b64Salt, b64Hash)
    return encoded, nil
}

func VerifyPassword(encoded, password string) (bool, error) {
    parts := strings.Split(encoded, "$")
    if len(parts) != 6 {
        return false, fmt.Errorf("invalid hash format")
    }

    var memory uint32
    var time uint32
    var threads uint8
    _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
    if err != nil {
        return false, fmt.Errorf("parse params: %w", err)
    }

    salt, err := base64.RawStdEncoding.DecodeString(parts[4])
    if err != nil {
        return false, fmt.Errorf("decode salt: %w", err)
    }

    hash, err := base64.RawStdEncoding.DecodeString(parts[5])
    if err != nil {
        return false, fmt.Errorf("decode hash: %w", err)
    }

    calc := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(hash)))
    if subtle.ConstantTimeCompare(hash, calc) == 1 {
        return true, nil
    }
    return false, nil
}
