package api

import (
	"GameNode/internal/shared"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/webdav"
	"net/http"
	"strings"
)

func basicAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, pass, hasAuth := c.Request.BasicAuth()

		if hasAuth && user == "admin" && pass == shared.ConfigInstance.Token {
			c.Next()
			return
		} else {
			c.Writer.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			c.AbortWithStatus(http.StatusUnauthorized)
		}
	}
}

type DirFunc func(c *gin.Context) string

func WebDAVHandler(router *gin.Engine) {
	router.Use(serve(
		"/api/v1/webdav",
		basicAuth(),
		func(c *gin.Context) string {
			return shared.ConfigInstance.RootDir
		},
		func(c *gin.Context) bool {
			return true
		},
		func(req *http.Request, err error) {
			return
		},
	))
}

func serve(prefix string, authMiddleware gin.HandlerFunc, rootDir DirFunc,
	validator func(c *gin.Context) bool,
	logger func(req *http.Request, err error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, prefix) {
			authMiddleware(c)
			if c.IsAborted() {
				return
			}
		}

		fs := webdav.Dir(rootDir(c))
		w := webdav.Handler{
			Prefix:     prefix,
			FileSystem: fs,
			LockSystem: webdav.NewMemLS(),
			Logger:     logger,
		}
		if strings.HasPrefix(c.Request.URL.Path, w.Prefix) {
			if validator != nil && !validator(c) {
				c.AbortWithStatus(403)
				return
			}
			c.Status(200)
			w.ServeHTTP(c.Writer, c.Request)
			c.Abort()
		}
	}
}
