package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/gin-gonic/gin"
)

const idempotencyTTL = 24 * time.Hour

type bodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyWriter) Write(b []byte) (int, error) {
	if w.body != nil {
		w.body.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func Idempotency(store app.IdempotencyStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if store == nil {
			c.Next()
			return
		}

		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}

		bodyBytes, _ := io.ReadAll(c.Request.Body)
		_ = c.Request.Body.Close()
		c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))

		hash := sha256.Sum256(bodyBytes)
		reqHash := hex.EncodeToString(hash[:])

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		userID, _ := UserID(c)

		rec, err := store.Get(c.Request.Context(), key, userID, c.Request.Method, path)
		if err != nil {
			writeIdempotencyError(c, http.StatusInternalServerError, errcode.CodeInternal, errcode.MsgInternal)
			return
		}
		if rec != nil {
			if rec.RequestHash != reqHash {
				writeIdempotencyError(c, http.StatusConflict, errcode.CodeIdempotencyConflict, errcode.MsgIdempotencyConflict)
				return
			}
			if rec.Status == 0 {
				writeIdempotencyError(c, http.StatusConflict, errcode.CodeIdempotencyInProgress, errcode.MsgIdempotencyInProgress)
				return
			}
			if rec.Status > 0 && len(rec.ResponseBody) > 0 {
				c.Header("Content-Type", "application/json")
				c.Status(rec.Status)
				_, _ = c.Writer.Write(rec.ResponseBody)
				return
			}
		}

		if rec == nil {
			record := app.IdempotencyRecord{
				Key:          key,
				UserID:       userID,
				Method:       c.Request.Method,
				Path:         path,
				RequestHash:  reqHash,
				Status:       0,
				ResponseBody: []byte(`{}`),
				ExpiresAt:    time.Now().Add(idempotencyTTL),
			}
			if err := store.Insert(c.Request.Context(), &record); err != nil {
				writeIdempotencyError(c, http.StatusInternalServerError, errcode.CodeInternal, errcode.MsgInternal)
				return
			}
			rec, _ = store.Get(c.Request.Context(), key, userID, c.Request.Method, path)
			if rec != nil && rec.RequestHash != reqHash {
				writeIdempotencyError(c, http.StatusConflict, errcode.CodeIdempotencyConflict, errcode.MsgIdempotencyConflict)
				return
			}
			if rec != nil && rec.Status > 0 && len(rec.ResponseBody) > 0 {
				c.Header("Content-Type", "application/json")
				c.Status(rec.Status)
				_, _ = c.Writer.Write(rec.ResponseBody)
				return
			}
		}

		bw := &bodyWriter{ResponseWriter: c.Writer, body: &bytes.Buffer{}}
		c.Writer = bw

		c.Next()

		status := c.Writer.Status()
		if status >= 200 && status < 300 {
			_ = store.UpdateResponse(c.Request.Context(), key, userID, c.Request.Method, path, status, bw.body.Bytes())
			return
		}
		_ = store.Delete(c.Request.Context(), key, userID, c.Request.Method, path)
	}
}

func writeIdempotencyError(c *gin.Context, status int, code, message string) {
	meta := gin.H{}
	if v, ok := c.Get("request_id"); ok {
		if rid, ok := v.(string); ok && rid != "" {
			meta["request_id"] = rid
		}
	}
	payload := gin.H{"error": gin.H{"code": code, "message": message}}
	if len(meta) > 0 {
		payload["meta"] = meta
	}
	c.AbortWithStatusJSON(status, payload)
}
