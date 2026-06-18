package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type AuthPayload struct {
	UserID   int64  `json:"user_id"`
	UserName string `json:"user_name"`
	Handle   string `json:"handle"`
	TenantID int64  `json:"tenant_id"`
	Did      string `json:"did"`
	Platform int32  `json:"platform"`
	Exp      int64  `json:"exp"`
}

func ParseAndVerifyJWT(jwtToken string, secret string) (*AuthPayload, error) {
	// JWT 解析只做最小校验：仅接受 HS256，并校验 exp。
	// session 是否仍然有效，交给 Authenticator 通过 Redis 二次确认。
	if jwtToken == "" {
		return nil, errJWTEmpty
	}
	parts := strings.Split(jwtToken, ".")
	if len(parts) != 3 {
		return nil, errJWTMalformed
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
		return nil, errJWTAlgInvalid
	}

	// HMAC 使用常量时间比较，避免通过耗时差异泄露签名信息。
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expected := mac.Sum(nil)

	actual, err := decodeJWTPart(parts[2])
	if err != nil {
		return nil, err
	}
	if !hmac.Equal(actual, expected) {
		return nil, errJWTSignature
	}

	payloadBuf, err := decodeJWTPart(parts[1])
	if err != nil {
		return nil, err
	}
	payload, err := decodePayload(payloadBuf)
	if err != nil {
		return nil, err
	}
	if payload.Exp == 0 {
		return nil, errJWTExpNotFound
	}
	if payload.Exp <= time.Now().Unix() {
		return nil, errJWTExpired
	}
	return payload, nil
}

func decodeJWTPart(part string) ([]byte, error) {
	if buf, err := base64.RawURLEncoding.DecodeString(part); err == nil {
		return buf, nil
	}
	return base64.URLEncoding.DecodeString(part)
}

func decodePayload(buf []byte) (*AuthPayload, error) {
	decoder := json.NewDecoder(bytes.NewReader(buf))
	// UseNumber 避免 user_id 这类大整数 claim 在 float64 解码过程中丢精度。
	decoder.UseNumber()

	claims := map[string]interface{}{}
	if err := decoder.Decode(&claims); err != nil {
		return nil, err
	}

	userID, err := int64Claim(claims, "user_id")
	if err != nil {
		return nil, err
	}
	tenantID, err := int64Claim(claims, "tenant_id")
	if err != nil {
		return nil, err
	}
	platform, err := int64Claim(claims, "platform")
	if err != nil {
		return nil, err
	}
	exp, err := int64Claim(claims, "exp")
	if err != nil {
		return nil, err
	}

	return &AuthPayload{
		UserID:   userID,
		UserName: stringClaim(claims, "user_name"),
		Handle:   stringClaim(claims, "handle"),
		TenantID: tenantID,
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
