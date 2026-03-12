package auth

import "github.com/daffahilmyf/split-bill-go/internal/security"

type Verifier struct {
    Manager *security.TokenManager
}

func (v *Verifier) Verify(token string) (string, error) {
    return v.Manager.Verify(token)
}
