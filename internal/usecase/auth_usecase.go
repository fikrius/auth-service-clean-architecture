package usecase

import (
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "time"
    "crypto/rand"
    "encoding/base64"

    "golang.org/x/crypto/bcrypt"

    "auth-service/internal/entity"
    "auth-service/internal/repo"
    "auth-service/internal/platform"
)

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrInvalidRefresh     = errors.New("invalid refresh token")
)

type AuthUsecase interface {
    Login(email, password string) (accessToken string, refreshToken string, err error)
    Refresh(refreshToken string) (newAccess string, newRefresh string, err error)
}

type authUsecase struct {
    users repo.UserRepository
    refresh repo.RefreshRepository
    jwtSvc *platform.JWTService
    refreshTTL time.Duration
}

func NewAuthUsecase(u repo.UserRepository, r repo.RefreshRepository, j *platform.JWTService, refreshTTL time.Duration) AuthUsecase {
    return &authUsecase{
        users: u,
        refresh: r,
        jwtSvc: j,
        refreshTTL: refreshTTL,
    }
}

func (a *authUsecase) Login(email, password string) (string, string, error) {
    user, err := a.users.FindByEmail(email)
    if err != nil {
        return "", "", ErrInvalidCredentials
    }
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        return "", "", ErrInvalidCredentials
    }

    access, err := a.jwtSvc.GenerateAccessToken(user.ID, user.Email, user.Role)
    if err != nil {
        return "", "", err
    }

    // create refresh token
    raw, err := generateSecureTokenBase64(64)
    if err != nil {
        return "", "", err
    }
    hash := sha256.Sum256([]byte(raw))
    rt := &entity.RefreshToken{
        UserID: user.ID,
        TokenHash: hex.EncodeToString(hash[:]),
        ExpiresAt: time.Now().Add(a.refreshTTL),
    }
    if err := a.refresh.Create(rt); err != nil {
        return "", "", err
    }
    return access, raw, nil
}

func (a *authUsecase) Refresh(refreshToken string) (string, string, error) {
    h := sha256.Sum256([]byte(refreshToken))
    hashed := hex.EncodeToString(h[:])
    rec, err := a.refresh.FindByHash(hashed)
    if err != nil {
        return "", "", ErrInvalidRefresh
    }
    if time.Now().After(rec.ExpiresAt) {
        _ = a.refresh.Delete(rec.ID)
        return "", "", ErrInvalidRefresh
    }

    // fetch user
    user, err := a.users.FindByID(rec.UserID)
    if err != nil {
        return "", "", ErrInvalidRefresh
    }

    // issue new access token
    access, err := a.jwtSvc.GenerateAccessToken(user.ID, user.Email, user.Role)
    if err != nil {
        return "", "", err
    }

    // rotate refresh token (delete old + create new)
    _ = a.refresh.Delete(rec.ID)

    raw, err := generateSecureTokenBase64(64)
    if err != nil {
        return "", "", err
    }
    newHash := sha256.Sum256([]byte(raw))
    newRec := &entity.RefreshToken{
        UserID: user.ID,
        TokenHash: hex.EncodeToString(newHash[:]),
        ExpiresAt: time.Now().Add(a.refreshTTL),
    }
    if err := a.refresh.Create(newRec); err != nil {
        return "", "", err
    }

    return access, raw, nil
}

// generate secure random token and base64 encode it
func generateSecureTokenBase64(n int) (string, error) {
    b := make([]byte, n)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return base64.RawURLEncoding.EncodeToString(b), nil
}
