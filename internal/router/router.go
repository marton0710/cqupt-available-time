// Package router 注册公开页面、可选接口文档和业务路由。
package router

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"

	"cqupt-kebiao-go/internal/handler"
)

//go:embed openapi.json
var openAPI []byte

// New 创建 Gin 路由。所有学生数据接口均禁用浏览器及代理缓存。
func New(h *handler.Handler, web http.Handler, docsEnabled bool) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/", gin.WrapH(web))
	r.GET("/assets/*path", gin.WrapH(web))
	if docsEnabled {
		r.GET("/docs", func(c *gin.Context) {
			c.Request.URL.Path = "/docs.html"
			web.ServeHTTP(c.Writer, c.Request)
		})
		r.GET("/openapi.json", func(c *gin.Context) {
			c.Data(http.StatusOK, "application/json; charset=utf-8", openAPI)
		})
	}

	api := r.Group("/api", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
	})
	api.POST("/availability", h.Availability)
	api.GET("/curriculum/adjustments", h.Adjustments)
	student := api.Group("/curriculum/:student_id")
	student.GET("/curriculum.json", h.Schedule(false))
	student.GET("/curriculum.ics", h.Calendar(false))
	student.GET("/curriculum-next.json", h.Schedule(true))
	student.GET("/curriculum-next.ics", h.Calendar(true))
	student.GET("/overview", h.Overview)
	return r
}
