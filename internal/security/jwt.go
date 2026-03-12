package security

import (
    "crypto/rsa"
    "crypto/sha256"
    "crypto/x509"
    "encoding/pem"
    "fmt"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type TokenManager struct {
    privateKey *rsa.PrivateKey
    publicKey  *rsa.PublicKey
    issuer     string
    audience   string
    accessTTL  time.Duration
}

func NewTokenManager(privateKeyPath, publicKeyPath, issuer, audience string, accessTTL time.Duration) (*TokenManager, error) {
    priv, err := loadPrivateKey(privateKeyPath)
    if err != nil {
        return nil, err
    }
    pub, err := loadPublicKey(publicKeyPath)
    if err != nil {
        return nil, err
    }

    return &TokenManager{
        privateKey: priv,
        publicKey:  pub,
        issuer:     issuer,
        audience:   audience,
        accessTTL:  accessTTL,
    }, nil
}

func (m *TokenManager) GenerateAccessToken(userID string) (string, int) {
    expiresAt := time.Now().Add(m.accessTTL)
    claims := jwt.RegisteredClaims{
        Subject:   userID,
        Issuer:    m.issuer,
        Audience:  []string{m.audience},
        ExpiresAt: jwt.NewNumericDate(expiresAt),
        IssuedAt:  jwt.NewNumericDate(time.Now()),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
    signed, _ := token.SignedString(m.privateKey)

    return signed, int(m.accessTTL.Seconds())
}

func (m *TokenManager) Verify(tokenString string) (string, error) {
    token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (interface{}, error) {
        if t.Method != jwt.SigningMethodRS256 {
            return nil, fmt.Errorf("invalid signing method")
        }
        return m.publicKey, nil
    })
    if err != nil {
        return "", err
    }

    claims, ok := token.Claims.(*jwt.RegisteredClaims)
    if !ok || !token.Valid {
        return "", fmt.Errorf("invalid token")
    }

    if err := claims.Valid(); err != nil {
        return "", err
    }

    if claims.Issuer != m.issuer {
        return "", fmt.Errorf("invalid issuer")
    }

    if len(claims.Audience) == 0 || claims.Audience[0] != m.audience {
        return "", fmt.Errorf("invalid audience")
    }

    return claims.Subject, nil
}

func HashToken(token string) string {
    sum := sha256.Sum256([]byte(token))
    return fmt.Sprintf("%x", sum)
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    block, _ := pem.Decode(data)
    if block == nil {
        return nil, fmt.Errorf("invalid private key")
    }
    key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
    if err != nil {
        return nil, err
    }
    return key, nil
}

func loadPublicKey(path string) (*rsa.PublicKey, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    block, _ := pem.Decode(data)
    if block == nil {
        return nil, fmt.Errorf("invalid public key")
    }
    pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
    if err != nil {
        return nil, err
    }
    pub, ok := pubAny.(*rsa.PublicKey)
    if !ok {
        return nil, fmt.Errorf("invalid public key type")
    }
    return pub, nil
}
