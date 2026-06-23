package auth

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ping_chat/domain/cache"
	"ping_chat/pkg/constant"
	"ping_chat/pkg/xhttp"
)

const (
	ContextAuthPayload = "auth_payload"
)

var (
	ErrTokenEmpty     = errors.New("authorization token is empty")
	ErrTokenMalformed = errors.New("authorization token is malformed")
	ErrTokenAlg       = errors.New("jwt alg is invalid")
	ErrTokenSignature = errors.New("jwt signature is invalid")
	ErrTokenExpired   = errors.New("jwt token is expired")
	ErrTokenRevoked   = errors.New("jwt token is not active")
)

type Payload struct {
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Handle   string `json:"handle"`
	TenantID string `json:"tenant_id"`
	Did      string `json:"did"`
	Platform int32  `json:"platform"`
	Exp      int64  `json:"exp"`
}

type Verifier struct {
	secret string
	cache  cache.AuthCache
}

func NewVerifier(secret string) *Verifier {
	return &Verifier{secret: secret, cache: cache.NewAuthCache()}
}

func (v *Verifier) VerifyToken(ctx context.Context, jwtToken string) (*Payload, error) {
	payload, err := parseAndVerifyJWT(jwtToken, v.secret)
	if err != nil {
		return nil, err
	}

	ok, err := v.verifyTokenState(payload, jwtToken)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTokenRevoked
	}
	return payload, nil
}

func (v *Verifier) Middleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		payload, err := v.VerifyToken(ctx.Request.Context(), TokenFromHeader(ctx.Request))
		if err != nil {
			xhttp.Error(ctx, http.StatusUnauthorized, constant.MSG_PERMISSION_DENIED, err.Error())
			ctx.Abort()
			return
		}
		ctx.Set(ContextAuthPayload, payload)
		ctx.Next()
	}
}

func TokenFromHeader(req *http.Request) string {
	token := strings.TrimSpace(req.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		return strings.TrimSpace(token[7:])
	}
	return token
}

func PayloadFromContext(ctx *gin.Context) (*Payload, bool) {
	val, ok := ctx.Get(ContextAuthPayload)
	if !ok {
		return nil, false
	}
	payload, ok := val.(*Payload)
	return payload, ok
}

func (v *Verifier) verifyTokenState(payload *Payload, jwtToken string) (bool, error) {
	if payload.Did != "" {
		token, err := v.cache.GetUserDeviceToken(payload.UserID, payload.Did)
		if err != nil {
			return false, err
		}
		return token == jwtToken, nil
	}

	token, err := v.cache.GetUserToken(payload.UserID)
	if err != nil {
		return false, err
	}
	if token == jwtToken {
		return true, nil
	}

	token, err = v.cache.GetUserProxyToken(payload.UserID)
	if err != nil {
		return false, err
	}
	return token == jwtToken, nil
}

func parseAndVerifyJWT(jwtToken string, secret string) (*Payload, error) {
	if jwtToken == "" {
		return nil, ErrTokenEmpty
	}
	parts := strings.Split(jwtToken, ".")
	if len(parts) != 3 {
		return nil, ErrTokenMalformed
	}

	headerBuf, err := decodeJWTPart(parts[0])
	if err != nil {
		return nil, err
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err = json.Unmarshal(headerBuf, &header); err != nil {
		return nil, err
	}
	if header.Alg != "HS256" {
		return nil, ErrTokenAlg
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expected := mac.Sum(nil)
	actual, err := decodeJWTPart(parts[2])
	if err != nil {
		return nil, err
	}
	if !hmac.Equal(actual, expected) {
		return nil, ErrTokenSignature
	}

	payloadBuf, err := decodeJWTPart(parts[1])
	if err != nil {
		return nil, err
	}
	payload, err := decodePayload(payloadBuf)
	if err != nil {
		return nil, err
	}
	if payload.Exp <= time.Now().Unix() {
		return nil, ErrTokenExpired
	}
	return payload, nil
}

func decodeJWTPart(part string) ([]byte, error) {
	if buf, err := base64.RawURLEncoding.DecodeString(part); err == nil {
		return buf, nil
	}
	return base64.URLEncoding.DecodeString(part)
}

func decodePayload(buf []byte) (*Payload, error) {
	decoder := json.NewDecoder(bytes.NewReader(buf))
	decoder.UseNumber()
	claims := map[string]interface{}{}
	if err := decoder.Decode(&claims); err != nil {
		return nil, err
	}

	exp, err := int64Claim(claims, "exp")
	if err != nil {
		return nil, err
	}
	platform, _ := int64Claim(claims, "platform")
	return &Payload{
		UserID:   stringClaim(claims, "user_id"),
		UserName: stringClaim(claims, "user_name"),
		Handle:   stringClaim(claims, "handle"),
		TenantID: stringClaim(claims, "tenant_id"),
		Did:      stringClaim(claims, "did"),
		Platform: int32(platform),
		Exp:      exp,
	}, nil
}

func int64Claim(claims map[string]interface{}, key string) (int64, error) {
	val, ok := claims[key]
	if !ok || val == nil {
		return 0, fmt.Errorf("%s is missing", key)
	}
	switch v := val.(type) {
	case json.Number:
		return v.Int64()
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("%s has invalid type", key)
	}
}

func stringClaim(claims map[string]interface{}, key string) string {
	val, ok := claims[key]
	if !ok || val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}
