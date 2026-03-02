package middleware

import (
	"bytes"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"
	"time"
)

func GinZap(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		params, _ := io.ReadAll(c.Request.Body)
		//重新写入参数，否则绑定参数时会报错
		c.Request.Body = io.NopCloser(bytes.NewBuffer(params))
		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		// 参数过长
		if len(params) > 10000 {
			params = []byte("long params.")
		}

		switch {
		case statusCode >= 400 && statusCode <= 499:
			{
				logger.Warn("["+method+"]",
					zap.Int("status", statusCode),
					zap.String("latency", latency.String()),
					zap.String("ip", clientIP),
					zap.String("method", method),
					zap.String("path", path),
					zap.String("query", query),
					zap.String("params", fmt.Sprintf("%+v", string(params))),
					zap.String("ua", c.Request.UserAgent()),
					zap.String("error", c.Errors.String()),
				)
			}
		case statusCode >= 500:
			{
				logger.Error("["+method+"]",
					zap.Int("status", statusCode),
					zap.String("latency", latency.String()),
					zap.String("ip", clientIP),
					zap.String("method", method),
					zap.String("path", path),
					zap.String("query", query),
					zap.String("params", fmt.Sprintf("%+v", string(params))),
					zap.String("ua", c.Request.UserAgent()),
					zap.String("error", c.Errors.String()),
				)
			}
		default:
			logger.Info("["+method+"]",
				zap.Int("status", statusCode),
				zap.String("latency", latency.String()),
				zap.String("ip", clientIP),
				zap.String("method", method),
				zap.String("path", path),
				zap.String("query", query),
				zap.String("params", fmt.Sprintf("%+v", string(params))),
				zap.String("ua", c.Request.UserAgent()),
				zap.String("error", c.Errors.String()),
			)
		}
	}
}

func GinRecovery(stack bool, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Check for a broken connection, as it is not really a
				// condition that warrants a panic stack trace.
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") || strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}

				httpRequest, _ := httputil.DumpRequest(c.Request, false)
				if brokenPipe {
					logger.Error(c.Request.URL.Path,
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
					// If the connection is dead, we can't write a status to it.
					c.Error(err.(error)) // nolint: errcheck
					c.Abort()
					return
				}

				if stack {
					logger.Error("[Recovery from panic]",
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
						zap.String("stack", string(debug.Stack())),
					)
				} else {
					logger.Error("[Recovery from panic]",
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
				}
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
